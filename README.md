# GraphQL Go アプリケーション

このプロジェクトは、Go言語でGraphQLサーバーを実装したサンプルアプリケーションです。
[gqlgen](https://gqlgen.com/)を使用してスキーマファーストのアプローチで実装されています。

## 機能

- ユーザー情報の取得（クエリ）
- ユーザー一覧の取得
- 新しいユーザーの作成（ミューテーション）

## セットアップ

### 依存関係のインストール

```bash
go mod download
```

### スキーマからコードを生成

スキーマファイル（`schema.graphql`）を変更した場合は、以下のコマンドでコードを再生成します：

```bash
go run github.com/99designs/gqlgen generate
```

### サーバーの起動

```bash
go run main.go
```

サーバーは `http://localhost:8080` で起動します。

## GraphQLエンドポイント

- GraphQL API: `http://localhost:8080/graphql`
- GraphQL Playground: `http://localhost:8080/` (ブラウザでアクセス)

## 使用例

### すべてのユーザーを取得

```graphql
query {
  users {
    id
    name
    email
    age
  }
}
```

### IDでユーザーを取得

```graphql
query {
  user(id: "1") {
    id
    name
    email
    age
  }
}
```

### 新しいユーザーを作成

```graphql
mutation {
  createUser(input: {
    name: "田中次郎"
    email: "tanaka@example.com"
    age: 28
  }) {
    id
    name
    email
    age
  }
}
```

## プロジェクト構造

```
tst2/
├── schema.graphql          # GraphQLスキーマ定義
├── gqlgen.yml              # gqlgen設定ファイル
├── main.go                 # サーバーのエントリーポイント
├── go.mod                  # Goモジュールの依存関係定義
└── graph/                  # GraphQL関連のコード
    ├── generated.go        # 自動生成されたコード（編集不可）
    ├── models_gen.go       # 自動生成されたモデル（編集不可）
    ├── resolver.go         # リゾルバーの初期化とデータ管理
    └── schema.resolvers.go # リゾルバーの実装
```

## 技術スタック

- [gqlgen](https://gqlgen.com/) - GraphQLサーバーライブラリ
- Go 1.24.0+

## スキーマの変更方法

1. `schema.graphql` を編集
2. `go run github.com/99designs/gqlgen generate` を実行してコードを再生成
3. `graph/schema.resolvers.go` に必要なリゾルバー実装を追加
