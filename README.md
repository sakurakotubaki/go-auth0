# Auth0 + Echo Web Application

Auth0のOIDC/OAuth2フローを使った認証付きWebアプリケーション。

## セットアップ

### 1. Auth0 Dashboard 設定

| 設定項目 | 値 |
|---|---|
| Application Type | Regular Web Application |
| Allowed Callback URLs | `http://localhost:3000/callback` |
| Allowed Logout URLs | `http://localhost:3000` |
| Allowed Web Origins | `http://localhost:3000` |

### 2. 環境変数

`.env` に以下を設定:

```
AUTH0_DOMAIN='your-tenant.us.auth0.com'
AUTH0_CLIENT_ID='your-client-id'
AUTH0_CLIENT_SECRET='your-client-secret'
AUTH0_CALLBACK_URL='http://localhost:3000/callback'
SESSION_SECRET='your-random-secret'
```

### 3. 起動

```bash
go run .
```

## エンドポイント一覧

| メソッド | パス | 認証 | 説明 | レスポンス |
|---|---|---|---|---|
| GET | `/` | 不要 | ホームページ | HTML（Login/Signupボタン） |
| GET | `/login` | 不要 | ログイン開始 | 302 → Auth0ログインページ |
| GET | `/signup` | 不要 | サインアップ開始 | 302 → Auth0サインアップページ |
| GET | `/callback` | 不要 | Auth0コールバック | 302 → `/user` |
| GET | `/logout` | 不要 | ログアウト | 302 → Auth0ログアウト → `/` |
| GET | `/user` | **必要** | プロフィールページ | HTML（アバター、名前、メール、クレーム） |
| GET | `/api/user` | **必要** | プロフィールAPI | JSON |

### `/api/user` レスポンス例

```json
{
  "aud": "dPy4ssRTV4Q0itMLU17GboMmTUtRwVqx",
  "email": "user@example.com",
  "email_verified": true,
  "exp": 1743465600,
  "iat": 1743429600,
  "iss": "https://dev-z7h6b1s3oyyz43v8.us.auth0.com/",
  "name": "User Name",
  "nickname": "user",
  "picture": "https://s.gravatar.com/avatar/...",
  "sub": "auth0|abc123",
  "updated_at": "2026-03-31T00:00:00.000Z"
}
```

### 未認証で `/user` や `/api/user` にアクセスした場合

`307 Temporary Redirect` → `/` にリダイレクトされる。

## 認証フロー

### ログインフロー

```mermaid
sequenceDiagram
    participant B as Browser
    participant E as Echo Server<br/>localhost:3000
    participant A as Auth0

    B->>E: GET /login
    Note over E: ランダムstate生成<br/>セッションに保存
    E-->>B: 307 Redirect

    B->>A: GET /authorize<br/>?client_id=...&state=...&redirect_uri=...
    Note over A: ログインページ表示
    A-->>B: ログインフォーム HTML

    B->>A: POST (メール/パスワード送信)
    Note over A: 認証成功<br/>認可コード発行
    A-->>B: 302 Redirect

    B->>E: GET /callback?code=...&state=...
    Note over E: ① state検証（CSRF防止）
    E->>A: POST /oauth/token<br/>(認可コード交換)
    A-->>E: access_token + id_token
    Note over E: ② IDトークン検証<br/>③ クレーム抽出<br/>④ セッションに保存
    E-->>B: 307 Redirect → /user

    B->>E: GET /user
    Note over E: セッションからプロフィール取得
    E-->>B: 200 HTML（プロフィール表示）
```

### サインアップフロー

```mermaid
sequenceDiagram
    participant B as Browser
    participant E as Echo Server<br/>localhost:3000
    participant A as Auth0

    B->>E: GET /signup
    Note over E: ランダムstate生成<br/>セッションに保存
    E-->>B: 307 Redirect

    B->>A: GET /authorize<br/>?screen_hint=signup&...
    Note over A: サインアップページ表示
    A-->>B: サインアップフォーム HTML

    B->>A: POST (新規ユーザー情報送信)
    Note over A: ユーザー作成<br/>認可コード発行
    A-->>B: 302 Redirect

    B->>E: GET /callback?code=...&state=...
    Note over E: （以降ログインと同じ）
    E-->>B: 307 Redirect → /user
```

### ログアウトフロー

```mermaid
sequenceDiagram
    participant B as Browser
    participant E as Echo Server<br/>localhost:3000
    participant A as Auth0

    B->>E: GET /logout
    Note over E: セッション破棄<br/>（MaxAge = -1）
    E-->>B: 307 Redirect

    B->>A: GET /v2/logout<br/>?client_id=...&returnTo=http://localhost:3000
    Note over A: Auth0セッション破棄
    A-->>B: 302 Redirect

    B->>E: GET /
    E-->>B: 200 HTML（ホームページ）
```

### 認証ミドルウェア

```mermaid
flowchart TD
    A[GET /user or /api/user] --> B{セッションに<br/>profileあり?}
    B -->|Yes| C[ハンドラー実行<br/>プロフィール返却]
    B -->|No| D[307 Redirect → /]
```

## Account

email: your-email
PW: 1234!@#$Abcd
