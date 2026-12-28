package unlock

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/module/user"
	"duanju/server/internal/platform/wechat"
)

// lockTTL 解锁数据有效期（官方建议 2 小时）。
const lockTTL = 2 * time.Hour

// Dramas 读剧目（drama.Service 实现）。
type Dramas interface {
	Get(ctx context.Context, id string) (drama.Card, error)
}

// Users 读用户（user.Service 实现）。
type Users interface {
	Get(ctx context.Context, id string) (user.User, error)
}

// SessionKeys 读用户最新的微信会话（auth.SessionKeyStore 实现）。
type SessionKeys = auth.SessionReader

// Spender 扣泡泡（wallet.Service 实现）。orderID 相同的重复调用不会重复扣。返回扣后总余额，拿不到时为 -1。
type Spender interface {
	Spend(ctx context.Context, userID, ip, orderID string, amount int64, title, productID string) (int64, error)
}

// History 上次看到第几集（follow.Service 实现），0 表示没看过。
type History interface {
	LastSerial(ctx context.Context, userID, dramaID string) (int, error)
}

// Members 会员有效期（member.Service 实现）：有效时返回到期时间，否则零值。
type Members interface {
	ActiveUntil(ctx context.Context, userID string) (time.Time, error)
}

// Service 解锁业务。
type Service struct {
	members  Members
	history  History
	repo     Repo
	spender  Spender
	dramas   Dramas
	users    Users
	sessions SessionKeys
	keyMode  string
	appID    string // 剧目没写 srcAppid 时，默认是我们自己提审
	now      func() time.Time
}

// NewService 创建解锁业务。keyMode 见 wechat.LockKeyString / LockKeyDecoded。
func NewService(repo Repo, spender Spender, dramas Dramas, users Users, sessions SessionKeys, keyMode, appID string) *Service {
	return &Service{repo: repo, spender: spender, dramas: dramas, users: users, sessions: sessions, keyMode: keyMode, appID: appID, now: time.Now}
}

// UseMembers 会员有效期内所有集都能看。
func (s *Service) UseMembers(m Members) { s.members = m }

// UseHistory 播放票据不带集号时，从观看记录里取上次的集。
func (s *Service) UseHistory(h History) { s.history = h }

// Buy 用泡泡解锁一集：已能看直接返回；否则扣币（单号由用户+剧+集确定，重复请求不会重复扣）后写解锁记录。
// 解锁后直接在已取到的状态上标记这一集再加密，不再整套重查一遍。
func (s *Service) Buy(ctx context.Context, userID, ip, dramaID string, serialNo int) (Access, error) {
	d, st, err := s.check(ctx, userID, dramaID, serialNo)
	if err != nil {
		return Access{}, err
	}
	if st.unlocked[serialNo-1] {
		return s.access(d, st, serialNo)
	}
	title := fmt.Sprintf("解锁《%s》第 %d 集", d.Title, serialNo)
	productID := fmt.Sprintf("%s-%d", dramaID, serialNo)
	bal, err := s.spender.Spend(ctx, userID, ip, unlockOrderID(userID, dramaID, serialNo), d.Price, title, productID)
	if err != nil {
		return Access{}, err
	}
	if err := s.Grant(ctx, userID, dramaID, serialNo, SourceCoin); err != nil {
		return Access{}, err
	}
	st.unlocked[serialNo-1] = true
	a, err := s.access(d, st, serialNo)
	if bal >= 0 {
		a.Balance = &bal
	}
	return a, err
}

// unlockOrderID 扣币单号：ul + 30 位哈希，共 32 位。
func unlockOrderID(userID, dramaID string, serialNo int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", userID, dramaID, serialNo)))
	return "ul" + hex.EncodeToString(h[:])[:30]
}

// Ticket 播放票据。serialNo 为 0 表示从上次看到的集继续。
func (s *Service) Ticket(ctx context.Context, userID, dramaID string, serialNo int) (Ticket, error) {
	d, err := s.playable(ctx, dramaID)
	if err != nil {
		return Ticket{}, err
	}
	if serialNo < 0 || serialNo > d.TotalEpisodes {
		return Ticket{}, fmt.Errorf("%w: 没有这一集", httpx.ErrBadRequest)
	}
	st, err := s.load(ctx, userID, d, serialNo == 0)
	if err != nil {
		return Ticket{}, err
	}
	if serialNo == 0 && st.last <= d.TotalEpisodes {
		serialNo = st.last // 取不到记录时为 0，插件默认从第 1 集
	}
	data, exp, err := s.encrypt(d, st)
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{
		MediaDramaID: d.MediaDramaID, SrcAppID: s.srcAppID(d), SerialNo: serialNo, LockData: data,
		FreeEpisodes: d.FreeEpisodes, TotalEpisodes: d.TotalEpisodes, Price: d.Price, ExpireAt: exp,
	}, nil
}

// Check 判断某一集能不能看，同时返回最新的全剧解锁数据。
func (s *Service) Check(ctx context.Context, userID, dramaID string, serialNo int) (Access, error) {
	d, st, err := s.check(ctx, userID, dramaID, serialNo)
	if err != nil {
		return Access{}, err
	}
	return s.access(d, st, serialNo)
}

func (s *Service) check(ctx context.Context, userID, dramaID string, serialNo int) (*drama.Drama, playState, error) {
	d, err := s.playable(ctx, dramaID)
	if err != nil {
		return nil, playState{}, err
	}
	if serialNo < 1 || serialNo > d.TotalEpisodes {
		return nil, playState{}, fmt.Errorf("%w: 没有这一集", httpx.ErrBadRequest)
	}
	st, err := s.load(ctx, userID, d, false)
	return d, st, err
}

func (s *Service) access(d *drama.Drama, st playState, serialNo int) (Access, error) {
	data, _, err := s.encrypt(d, st)
	if err != nil {
		return Access{}, err
	}
	return Access{SerialNo: serialNo, CanPlay: st.unlocked[serialNo-1], LockData: data, Price: d.Price}, nil
}

// Grant 写入解锁记录（M5 购买、运营赠送用）。幂等。
func (s *Service) Grant(ctx context.Context, userID, dramaID string, serialNo int, source string) error {
	return s.repo.Add(ctx, Record{UserID: userID, DramaID: dramaID, SerialNo: serialNo, Source: source, CreatedAt: s.now()})
}

func (s *Service) playable(ctx context.Context, dramaID string) (*drama.Drama, error) {
	c, err := s.dramas.Get(ctx, dramaID)
	if err != nil {
		return nil, err
	}
	if c.Drama.MediaDramaID == "" {
		return nil, fmt.Errorf("%w: 这部剧正在准备中，敬请期待", httpx.ErrConflict)
	}
	return c.Drama, nil
}

func (s *Service) srcAppID(d *drama.Drama) string {
	if d.SrcAppID != "" {
		return d.SrcAppID
	}
	return s.appID
}

// playState 生成解锁数据要用的状态。
type playState struct {
	unlocked []bool       // 每一集能不能看
	until    time.Time    // 会员到期时间（非会员为零值）：加密数据不能比它更晚过期
	sess     auth.Session // openid 与 session_key
	last     int          // 上次看到第几集（只有需要时才取），0 表示没有
}

// load 同时取会员、解锁记录、会话（以及观看记录），这几样互不依赖，串行取会让播放多等几次往返。
func (s *Service) load(ctx context.Context, userID string, d *drama.Drama, withHistory bool) (playState, error) {
	var st playState
	var nos []int
	g, gctx := errgroup.WithContext(ctx)
	if s.members != nil {
		g.Go(func() (err error) { st.until, err = s.members.ActiveUntil(gctx, userID); return })
	}
	g.Go(func() (err error) { nos, err = s.repo.Episodes(gctx, userID, d.ID); return })
	g.Go(func() (err error) { st.sess, err = auth.LoadSession(gctx, s.sessions, s.users, userID); return })
	if withHistory && s.history != nil {
		g.Go(func() error {
			if no, err := s.history.LastSerial(gctx, userID, d.ID); err == nil {
				st.last = no // 取不到不影响播放
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return playState{}, err
	}
	st.unlocked = unlockedList(d, st.until, nos)
	return st, nil
}

// unlockedList 每一集能不能看：会员有效时全部能看；否则前 FreeEpisodes 集免费，加上解锁记录。
func unlockedList(d *drama.Drama, memberUntil time.Time, nos []int) []bool {
	out := make([]bool, d.TotalEpisodes)
	if !memberUntil.IsZero() {
		for i := range out {
			out[i] = true
		}
		return out
	}
	for i := 0; i < d.FreeEpisodes && i < len(out); i++ {
		out[i] = true
	}
	for _, no := range nos {
		if no >= 1 && no <= len(out) {
			out[no-1] = true
		}
	}
	return out
}

// encrypt 加密解锁数据。会员到期时间早于默认有效期时，以会员到期为准（会员到期后不能继续看）。
func (s *Service) encrypt(d *drama.Drama, st playState) (string, time.Time, error) {
	key, err := wechat.LockKey(st.sess.SessionKey, s.keyMode)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%w: 登录已过期，请重新进入", httpx.ErrUnauthorized)
	}
	exp := s.now().Add(lockTTL)
	if !st.until.IsZero() && st.until.Before(exp) {
		exp = st.until
	}
	data, err := wechat.EncryptLockData(wechat.LockData{
		OpenID: st.sess.OpenID, SrcAppID: s.srcAppID(d), DramaID: d.MediaDramaID,
		SerialList: wechat.CompressSerials(st.unlocked), DataExpireAt: exp.Unix(),
	}, key)
	return data, exp, err
}
