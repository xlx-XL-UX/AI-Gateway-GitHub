# Internal test deployment

This deployment keeps New API upgrade-friendly by enabling restrictions with
environment variables rather than removing registration, payment, referral, or
cross-border code.

## Start

```powershell
.\deploy.ps1
```

Only host ports 80 and 443 are published by Compose. Port 22 remains the host
SSH service and is not managed by this stack. PostgreSQL, Redis, and New API's
port 3000 are reachable only inside Docker networks.

On an Ubuntu host, review the current SSH configuration and then run
`sudo sh firewall-ufw.sh` to allow only inbound TCP 22, 80, and 443. Do not run
the script before confirming that SSH is actually listening on port 22.

The first start creates a 30-day self-signed certificate. Replace
`certs/fullchain.pem` and `certs/privkey.pem` with the real certificate before
remote testing. Set `PUBLIC_HOST` in `.env` to the actual hostname.

## Switch to public operation

Set `INTERNAL_TEST_MODE=false`, configure reviewed legal documents and real TLS,
then explicitly configure registration, payment, referral, and cross-border
channel settings in the admin console. No database migration is required for
that switch.
