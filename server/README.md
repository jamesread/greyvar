# server

The Greyvar server that clients connect to.

## Joining from another device

The pause menu's **Join QR code** shows a QR code that another device (a
phone, a friend's laptop) scans to open the game. The server makes the code
(`/api/join-qr`, with the address at `/api/join-url`; `pkg/greyvarserver/join.go`)
from its public address:

- `GREYVAR_PUBLIC_URL`, when set: e.g. a hostname, a port forwarded through
  your router, or the vite dev server (`https://<this machine>:5173/`) while
  developing.
- Otherwise `https://<public interface address>:8443/`: the address of the
  network interface the machine's default route uses (typically its LAN
  address), on the server's port. The server logs it at startup ("Players
  join at ...").

The server's certificate is self-signed, so a phone will show a certificate
warning the first time.
