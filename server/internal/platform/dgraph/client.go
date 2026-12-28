// Package dgraph 封装 Dgraph 客户端：连接（ACL 账号 + namespace）、只读查询、upsert、带冲突重试的事务、schema 应用。
// DQL 字符串只能写在各模块的 data*.go 里，这里只提供执行能力。
package dgraph

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/dgraph-io/dgo/v250"
	"github.com/dgraph-io/dgo/v250/protos/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Config 连接参数。与他人共用 Dgraph 时必须使用本项目自己的 namespace 和账号（ADR 0003）。
type Config struct {
	Addr      string
	Namespace uint64
	User      string
	Password  string
}

// 单次操作的超时：Dgraph 卡顿（GC、整理、选主）时不让请求无限挂起堆积。请求自己的截止时间更早时以更早的为准。
const (
	opTimeout     = 10 * time.Second
	schemaTimeout = 2 * time.Minute
	// 整份目录一次查询返回，gRPC 默认只收 4MB，剧目多了会超限
	maxRecvMsgSize = 64 << 20
)

// Client Dgraph 客户端。
type Client struct {
	dg *dgo.Dgraph
}

// Open 连接 Dgraph 并登录到指定 namespace。
func Open(cfg Config) (*Client, error) {
	if cfg.User == "groot" {
		return nil, errors.New("dgraph: 不要使用 groot 账号，请为本项目创建专用账号（ADR 0003）")
	}
	opts := []dgo.ClientOption{
		dgo.WithGrpcOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
		dgo.WithGrpcOption(grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(maxRecvMsgSize))),
	}
	if cfg.User != "" {
		opts = append(opts, dgo.WithACLCreds(cfg.User, cfg.Password), dgo.WithNamespace(cfg.Namespace))
	}
	dg, err := dgo.NewClient(cfg.Addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("dgraph: 连接 %s: %w", cfg.Addr, err)
	}
	return &Client{dg: dg}, nil
}

// Close 关闭连接。
func (c *Client) Close() { c.dg.Close() }

// Ping 用一个最小查询确认连接和权限可用。
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.dg.NewReadOnlyTxn().Query(ctx, `{ q(func: uid(0x1)) { uid } }`)
	return err
}

// Query 只读查询，把结果 JSON 解析到 out。
// 不用 BestEffort：它读的可能是旧快照，刚提交的写入（例如刚创建的订单）会偶尔查不到，导致"订单不存在"。
func (c *Client) Query(ctx context.Context, q string, vars map[string]string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	txn := c.dg.NewReadOnlyTxn()
	resp, err := txn.QueryWithVars(ctx, q, vars)
	if err != nil {
		return fmt.Errorf("dgraph: 查询: %w", err)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(resp.Json, out); err != nil {
		return fmt.Errorf("dgraph: 解析查询结果: %w", err)
	}
	return nil
}

// Upsert 执行 upsert 块（查询 + 条件变更）并立即提交；遇到事务冲突有限次重试。
// 返回值里的 Json 是查询部分的结果，Uids 是新建节点的 uid。
func (c *Client) Upsert(ctx context.Context, query string, vars map[string]string, mutations ...*api.Mutation) (*api.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	var resp *api.Response
	err := retryAborted(ctx, func() error {
		req := &api.Request{Query: query, Vars: vars, Mutations: mutations, CommitNow: true}
		r, err := c.dg.NewTxn().Do(ctx, req)
		resp = r
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("dgraph: upsert: %w", err)
	}
	return resp, nil
}

// InTxn 在一个读写事务里执行 fn 并提交；事务冲突时整个 fn 重试（最多 3 次），fn 必须可重复执行。
func (c *Client) InTxn(ctx context.Context, fn func(ctx context.Context, txn *dgo.Txn) error) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	return retryAborted(ctx, func() error {
		txn := c.dg.NewTxn()
		defer func() { _ = txn.Discard(ctx) }()
		if err := fn(ctx, txn); err != nil {
			return err
		}
		return txn.Commit(ctx)
	})
}

// ApplySchema 设置 schema。Dgraph 的 schema 变更是幂等的：重复设置相同内容不会改变数据。
func (c *Client) ApplySchema(ctx context.Context, schema string) error {
	ctx, cancel := context.WithTimeout(ctx, schemaTimeout)
	defer cancel()
	if err := c.dg.SetSchema(ctx, schema); err != nil {
		return fmt.Errorf("dgraph: 设置 schema: %w", err)
	}
	return nil
}

// retryAborted 事务冲突时退避重试，最多 3 次；退避带随机抖动，避免冲突双方同时重试再次撞上。
func retryAborted(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = fn()
		if !errors.Is(err, dgo.ErrAborted) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(20*(attempt+1)+rand.IntN(20)) * time.Millisecond):
		}
	}
	return err
}
