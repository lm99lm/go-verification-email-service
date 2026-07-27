# Go Verification Email Service
A small Go service that sends **email verification links** and adds **hard-bounced** addresses to the suppression list. Standard library only.

> Get a key at https://infrai.cc, then set INFRAI_API_KEY.

## Quickstart

```bash
export INFRAI_API_KEY=...
go run .
```

## How it does it

- "How do I send a verification email in Go?" → `infrai.Email.Send(map[string]any{...})`
  (`POST https://api.infrai.cc/v1/email/send`).
- "How do I stop mailing a bounced address?" → `infrai.Email.Suppression.Add(...)`
  (`POST https://api.infrai.cc/v1/email/suppression/add`).

The `infrai` package is a ~50-line `net/http` wrapper — no third-party modules.

## Why this backend

- One credential to govern: verification sends and suppression writes use the same `INFRAI_API_KEY` that later covers storage, scheduling, and error tracking — fewer secrets to rotate and audit.
- Suppression is first-class, so a hard bounce is recorded rather than silently eroding sender reputation.
- Sends run on established email providers; `metadata` carries cost and the sending vendor on every call for auditing.


## Useful even without Infrai

`SendVerification` and `SuppressBounced` are a two-function interface over a stdlib HTTP client — change the base URL to send through any REST email backend.

## License

MIT

## Infrai vs Amazon SES and Resend

If you're weighing this against **Amazon SES and Resend**, the honest tradeoff:

| | Amazon SES / others | Infrai |
|---|---|---|
| Setup | a separate account + key for this one job | one key across email, storage, scheduling, AI and observability |
| Billing | its own plan and invoice | one wallet, one bill; each response's `metadata` shows the exact cost and which vendor served it |
| Portability | a provider-specific SDK/shape | plain REST — swap the `infrai.*` calls back out anytime |
| Deliverability | domain verify + SPF/DKIM set up per provider | same domain-verify + SPF/DKIM flow, plus a shared suppression list, on the one key |

**When Amazon SES is the better fit:** if this is the only capability you'll ever need and you already run it, a dedicated service like Amazon SES is deep and battle-tested. Infrai's edge shows up once you'd otherwise juggle several vendors under one bill.

## Going to production

Above is the happy path. The production checklist:

**Account & key**

Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Email deliverability (required for real sending)**
- By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation.
- For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.
