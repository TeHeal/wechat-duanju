package dgraph

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/dgraph-io/dgo/v250/protos/api"
)

// SchemaStep 一个模块的 schema 片段（谓词定义 + 类型定义）。
// 各模块在自己的 schema.go 里声明，启动时由 app 汇总后一次性应用。
type SchemaStep struct {
	Module string
	Schema string
}

// metaSchema 记录"上次应用的 schema 内容哈希"。放在 Dgraph 里而不是 Redis：数据库被重建时记录也跟着没了，不会误跳过。
const metaSchema = `# schema 应用记录
schema_meta.key: string @index(exact) @upsert .
schema_meta.hash: string .
type SchemaMeta {
  schema_meta.key
  schema_meta.hash
}`

const (
	qSchemaHash = `{ q(func: eq(schema_meta.key, "schema")) { schema_meta.hash } }`
	qSchemaMeta = `{ m as var(func: eq(schema_meta.key, "schema")) }`
)

// ApplySteps 合并所有模块的 schema 并应用。内容和上次应用的完全一样时跳过（返回 false）：
// Alter 是集群级操作，要走 Zero 和 raft，每次重启都发没有必要。
// 需要强制重新应用时（例如有人手工改过 schema），删掉 schema_meta 节点或改动任意 schema 即可。
func (c *Client) ApplySteps(ctx context.Context, steps ...SchemaStep) (applied bool, err error) {
	parts := make([]string, 0, len(steps)+1)
	for _, s := range steps {
		parts = append(parts, "# "+s.Module+"\n"+strings.TrimSpace(s.Schema))
	}
	parts = append(parts, metaSchema)
	schema := strings.Join(parts, "\n\n")
	sum := sha256.Sum256([]byte(schema))
	hash := hex.EncodeToString(sum[:])

	if c.appliedSchemaHash(ctx) == hash {
		return false, nil
	}
	if err := c.ApplySchema(ctx, schema); err != nil {
		return false, err
	}
	nquads := fmt.Sprintf("uid(m) <schema_meta.key> \"schema\" .\nuid(m) <schema_meta.hash> %q .\nuid(m) <dgraph.type> \"SchemaMeta\" .", hash)
	if _, err := c.Upsert(ctx, qSchemaMeta, nil, &api.Mutation{SetNquads: []byte(nquads)}); err != nil {
		return true, fmt.Errorf("dgraph: 记录 schema 哈希: %w", err)
	}
	return true, nil
}

// appliedSchemaHash 上次应用的 schema 哈希；没有记录（首次启动、谓词还不存在）或查询失败时返回空串，按需要应用处理。
func (c *Client) appliedSchemaHash(ctx context.Context) string {
	var out struct {
		Q []struct {
			Hash string `json:"schema_meta.hash"`
		} `json:"q"`
	}
	if err := c.Query(ctx, qSchemaHash, nil, &out); err != nil || len(out.Q) == 0 {
		return ""
	}
	return out.Q[0].Hash
}
