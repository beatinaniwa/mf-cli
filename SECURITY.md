# Security Policy

## Reporting a Vulnerability

本プロジェクトのセキュリティに関する問題を発見した場合は、**公開のIssueではなく**、以下の方法で非公開にご報告ください。

- GitHub の [Security Advisories](https://github.com/beatinaniwa/mf-cli/security/advisories/new) から報告

報告から **5営業日以内** に確認の返信を行い、修正方針をお伝えします。

## Credential Handling

mf-cli は OAuth 2.0 トークンやクライアントシークレットを扱います。利用時は以下の点にご注意ください。

- `token.json` や `config.json` をバージョン管理に含めないでください（`.gitignore` で除外済み）
- クライアントシークレットは環境変数（`MF_CLIENT_SECRET`）での管理を推奨します
- 共有環境では `token.json` のファイルパーミッション（0600）が適切に設定されていることを確認してください
