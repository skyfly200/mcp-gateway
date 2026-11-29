# Setup log (manual steps)

Steps a person must do once for the gateway to work at all. Kept separate from [TESTING.md](TESTING.md).
Mark each step `[x]` when done.

## Phase 1: Vercel, Neon, Tesla sign-in, read tools

- [x] 1. Create the GitHub repo `skyfly200/mcp-gateway` (public; no keys in it).
- [ ] 2. Tesla account: verified email and multi-factor sign-in on.
- [ ] 3. Partner domain: `mcp.skylerfly.com` (chosen Nov 29). Add it to the Vercel project (Settings, Domains), then in Porkbun DNS add the record Vercel shows (usually CNAME `mcp` to `cname.vercel-dns.com`).
- [x] 4. Make the Tesla key pair on your own machine. Keep `private-key.pem` off the repo and off Vercel.
  ```sh
  openssl ecparam -name prime256v1 -genkey -noout -out private-key.pem
  openssl ec -in private-key.pem -pubout -out public-key.pem
  ```
  Without openssl (Windows), Node makes the same pair:
  ```sh
  node -e "const c=require('crypto'),fs=require('fs');const k=c.generateKeyPairSync('ec',{namedCurve:'prime256v1'});fs.writeFileSync('private-key.pem',k.privateKey.export({type:'sec1',format:'pem'}));fs.writeFileSync('public-key.pem',k.publicKey.export({type:'spki',format:'pem'}))"
  ```
- [x] 5. Neon: free project `mcp-gateway` (id `soft-haze-26529934`, aws-us-east-2, Postgres 18, database `neondb`) created Nov 25. Schema applied Nov 25 (9 tables). Rerun `DATABASE_URL=... pnpm db:migrate` after schema changes.
- [x] 6. Vercel: project `mcp-gateway` in team sky-fly, imported Nov 25 (live at `mcp-gateway-nine-tau.vercel.app`). `DATABASE_URL`, `ENCRYPTION_KEY` and `ADMIN_SECRET` set Nov 29; Neon connection confirmed. Still to set (see `.env.example`):
  `TESLA_PUBLIC_KEY` (text of `public-key.pem`), `TESLA_PARTNER_DOMAIN`, `TESLA_REDIRECT_URI`, `TESLA_API_BASE`. Redeploy after any change.
- [x] 7. (Nov 29, on mcp-gateway-nine-tau.vercel.app) Check `https://mcp.skylerfly.com/.well-known/appspecific/com.tesla.3p.public-key.pem` shows the public key.
- [x] 8. developer.tesla.com: create the app (personal use). Scopes: openid, offline_access, user data, vehicle information, vehicle location, vehicle commands, vehicle charging management. Allowed origin: `https://mcp.skylerfly.com`. Redirect URI: `https://mcp.skylerfly.com/api/auth/tesla/callback`. You accept Tesla's terms here.
- [x] 9. Add `TESLA_CLIENT_ID` and `TESLA_CLIENT_SECRET` to Vercel and redeploy.
- [x] 10. Tesla billing: add a payment method and set a low billing limit (for example $10). The default limit is $0, which disables the app.
- [x] 11. Register the domain with Tesla (once): `TESLA_CLIENT_ID=... TESLA_CLIENT_SECRET=... TESLA_PARTNER_DOMAIN=mcp.skylerfly.com pnpm tesla:register`. Expect status 200.
- [x] 12. Sign in with Tesla (done Nov 29 on the vercel.app domain): open `https://mcp.skylerfly.com/api/auth/tesla/login?key=<ADMIN_SECRET>` and approve every scope. The page should say "Tesla linked".
- [x] 13. Make an agent key (Nov 29: `skyler-test`, read tools only, tested): `DATABASE_URL=... pnpm client:create <agent-name> '*'`. Add the URL and key to the agent. This key gets read tools only.

## Phase 2: commands. Signing proxy code in `proxy/` (Nov 29); not deployed yet.

The proxy is Tesla's signing code (vehicle-command v0.4.1) in a small wrapper. Fly serves it over HTTPS on its free shared IP, and it only answers requests that carry the proxy secret. It stops when idle and starts on the next command (a few seconds). Cost: Fly bills only while it runs, plus a few cents of storage.

- [ ] 14. Make the proxy secret and save it: `node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"`
- [ ] 15. In PowerShell, from `proxy/`: `fly apps create skyfly-tesla-proxy`
- [ ] 16. Set the Fly secrets (the private key goes only here, never in Vercel or git):
  `$k = Get-Content C:\path\to\private-key.pem -Raw` then `fly secrets set --stage "TESLA_PRIVATE_KEY=$k" "PROXY_SECRET=<secret>"`
- [ ] 17. `fly deploy --ha=false` (one machine). Check `curl.exe https://skyfly-tesla-proxy.fly.dev/health` returns 200.
- [ ] 18. Vercel: set `TESLA_COMMAND_PROXY_URL=https://skyfly-tesla-proxy.fly.dev` and `TESLA_COMMAND_PROXY_SECRET=<secret>`, then redeploy. Leave `TESLA_COMMAND_PROXY_CA` unset.
- [ ] 19. Pair the virtual key: on your phone open `https://tesla.com/_ak/<partner domain>` (now `mcp-gateway-nine-tau.vercel.app`), approve in the Tesla app.
- [ ] 20. Give one agent commands, by name: `UPDATE mcp_clients SET allowed_commands = ARRAY['tesla_climate_*','tesla_set_*'] WHERE name = '<agent>'` (or `pnpm client:create <agent> '*' --commands ...`).

## Phase 3: telemetry. Not built yet.

- [ ] `telemetry.skylerfly.com` DNS to the Fly dedicated IPv4, plus its TLS cert.
- [ ] Car firmware 2024.26 or later.
