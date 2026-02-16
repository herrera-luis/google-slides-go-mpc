# Google OAuth Setup (Slides-Only)

Use this guide to configure OAuth for the Slides-focused server.

## 1) Enable API

In Google Cloud Console, enable:

- Google Slides API

## 2) Configure OAuth Consent Screen

Under **APIs & Services > OAuth consent screen**:

- Set app name and support email
- Add test users if app is in testing mode
- Add scopes:
  - `https://www.googleapis.com/auth/presentations`
  - `https://www.googleapis.com/auth/userinfo.email`
  - `https://www.googleapis.com/auth/userinfo.profile`

## 3) Create OAuth Client

Under **APIs & Services > Credentials**:

- Create credential: **OAuth client ID**
- Application type: **Desktop app**
- Copy client ID and client secret

## 4) Configure Server

Set environment variables:

```bash
export GOOGLE_CLIENT_ID="YOUR_CLIENT_ID.apps.googleusercontent.com"
export GOOGLE_CLIENT_SECRET="YOUR_CLIENT_SECRET"
```

Then create `config.json`:

```json
{
  "oauth": {
    "client_id": "${GOOGLE_CLIENT_ID}",
    "client_secret": "${GOOGLE_CLIENT_SECRET}",
    "redirect_uri": "http://localhost:8080/callback"
  },
  "services": {
    "accounts": { "enabled": true },
    "slides": { "enabled": true }
  }
}
```

## 5) Build Binary

If `./google-slides-go-mcp` does not exist yet, build it first from the project root:

```bash
go build -o google-slides-go-mcp .
```

## 6) Authenticate

Run:

```bash
./google-slides-go-mcp
```

Then complete authentication in browser. Account tokens are saved in `~/.google-slides-go-mcp-accounts/`.

Alternatively, you can run without building a binary:

```bash
go run .
```
