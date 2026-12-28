package wallet

import "duanju/server/internal/platform/dgraph"

// Schema 钱包流水的 Dgraph schema。
var Schema = dgraph.SchemaStep{Module: "wallet", Schema: `
txn.id: string @index(exact) @upsert .
txn.user_id: string @index(exact) .
txn.kind: string .
txn.coins: int .
txn.title: string .
txn.status: string @index(exact) .
txn.created_at: datetime @index(hour) .

type WalletTxn {
  txn.id
  txn.user_id
  txn.kind
  txn.coins
  txn.title
  txn.status
  txn.created_at
}
`}
