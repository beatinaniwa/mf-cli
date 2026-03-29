## テスト方針

### 原則
- TDD厳守: 新機能は必ずテストを先に書き、失敗確認してから実装
- 1サイクル1テスト: RED→GREEN→REFACTORを1テストずつ回す
- テスト不変: 実装をテストに合わせる。テストを書き換えて通すのは禁止
- 外部APIは必ずモック: httptest.NewServer でHTTPレベルでモックする
- ファイルI/Oは t.TempDir() で分離する

### テストファイル配置
- 各パッケージ内に `*_test.go` を配置（Goの標準慣例に従う）
- テストヘルパーは `internal/testutil/` に集約

### テスト実行
- `go test ./...` で全テスト実行
- `-race` フラグを常時有効にする
- カバレッジ: `go test -coverprofile=coverage.out ./...`

### 命名規則
- テスト関数: `Test<関数名>_<シナリオ>` (例: `TestClient_Get_WithExpiredToken`)
- テーブルドリブンテスト推奨
