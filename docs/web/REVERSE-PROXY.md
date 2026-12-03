# LiveDock HTTPS and reverse proxy

LiveDock Web and the managed device API must be served over HTTPS with a valid
certificate. This guide uses generic Nginx and Caddy examples with the reserved
documentation domain `livedock.example.com`. Replace it with your own domain.

The examples do not require a specific proxy product, cloud service, DNS
provider or home-lab topology.

## 1. Recommended topology

Use one HTTPS origin for:

- administration;
- monitoring;
- Web and managed device APIs;
- HLS;
- WebRTC signaling (WHEP).

```text
Browser / Android app
        |
        | HTTPS 443
        v
  Reverse proxy (TLS)
        |
        | HTTP loopback
        v
LiveDock Server 127.0.0.1:8080
  ├── HTML/API
  ├── /media/hls/...  -> MediaMTX 127.0.0.1:8888
  └── /media/whep/... -> MediaMTX 127.0.0.1:8889
```

The Server proxies the MediaMTX HTTP endpoints. Browsers must not reach
`8888`, `8889` or `9997` directly. WebRTC media uses UDP and does not pass
through the HTTP reverse proxy.

| Port | Exposure |
|---|---|
| `443/tcp` | HTTPS to the reverse proxy for the Web/PWA, managed Android API, HLS and WHEP signaling. |
| `8189/udp` | WebRTC ICE directly to MediaMTX from authorized client networks. |
| `8554/tcp` | Cleartext Android RTSP on a trusted LAN or inside the VPN. |
| `8080/tcp` | LiveDock Server, restricted to loopback or the dedicated proxy segment. |
| `8888/tcp`, `8889/tcp`, `9997/tcp` | HLS, WHEP and Control API on loopback. |

Managed Android with **HTTPS (HLS)** needs only TCP 443 on the client VLAN.
Forward `/api/v1/devices/media/hls/` with the `Authorization` header and honor
`Cache-Control: no-store`. Keep upstream HLS on loopback. A TCP relay for RTSP
publishes an additional port restricted to the trusted VLAN or VPN.

For separate client VLANs or a VPN, allow only the ports required by those
clients. Set `webrtcAdditionalHosts` to a MediaMTX address reachable from the
viewer network when ICE discovery cannot cover it. HLS remains on HTTPS and can
be selected when routing permits HTTPS only. Carry cleartext RTSP inside the
trusted segment or encrypted VPN and keep port 8554 away from the Internet.

If the proxy runs on another host, bind the Server to a private interface and
set `LIVEDOCK_SECURE_COOKIES=true`. Restrict the listener to the proxy network;
never expose plain HTTP to an untrusted network.

## 2. Server configuration

Example `/etc/livedock/server.env` behind HTTPS:

```bash
LIVEDOCK_LISTEN=127.0.0.1:8080
LIVEDOCK_DB=/var/lib/livedock/livedock.db
LIVEDOCK_MASTER_KEY=/etc/livedock/master.key
LIVEDOCK_PUBLIC_RTSP_BASE=rtsp://livedock.example.com:8554
LIVEDOCK_MEDIAMTX_API=http://127.0.0.1:9997
LIVEDOCK_MEDIAMTX_USER=livedock-server
LIVEDOCK_MEDIAMTX_PASSWORD=<strong-local-secret>
LIVEDOCK_MEDIAMTX_HLS=http://127.0.0.1:8888
LIVEDOCK_MEDIAMTX_WHEP=http://127.0.0.1:8889
LIVEDOCK_SECURE_COOKIES=true
LIVEDOCK_SESSION_TTL=12h
LIVEDOCK_AUTH_EXPIRE=30m
LIVEDOCK_PLAYBACK_GRANT_TTL=2m
LIVEDOCK_PLAYBACK_SESSION_TTL=5m
LIVEDOCK_DEVICE_ACCESS_TTL=30m
LIVEDOCK_DEVICE_REFRESH_TTL=720h
LIVEDOCK_DEVICE_PLAYBACK_TTL=720h
LIVEDOCK_TRUSTED_PROXIES=127.0.0.1/32
LIVEDOCK_ORIGIN_ALLOWED_CIDRS=
```

Notes:

- `LIVEDOCK_SECURE_COOKIES=true` is intended for HTTPS. Chromium accepted Secure
  cookies over the localhost SSH tunnel in the Alpha.3F homologation; other
  browsers were not tested, so use HTTPS for the general case.
- `LIVEDOCK_TRUSTED_PROXIES` must contain only proxies that actually forward
  `X-Forwarded-For` and `X-Forwarded-Proto`. Never use `0.0.0.0/0`.
- `LIVEDOCK_PUBLIC_RTSP_BASE` is the host/port shown to clients. It contains no
  credentials and must be reachable on the device LAN/VPN.
- `LIVEDOCK_DEVICE_*_TTL` controls the device API and RTSP credential lifetime.
- Keep `LIVEDOCK_ORIGIN_ALLOWED_CIDRS` empty in production unless an explicit
  test origin is required.

After changing:

```bash
sudo systemctl restart livedock-server
sudo systemctl status livedock-server
curl -fsS http://127.0.0.1:8080/healthz
```

## 3. Nginx example

```nginx
server {
    listen 443 ssl http2;
    server_name livedock.example.com;

    ssl_certificate     /etc/letsencrypt/live/livedock.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/livedock.example.com/privkey.pem;

    client_max_body_size 2m;

    # Never expose internal callbacks or the Control API.
    location ^~ /internal/ {
        return 404;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
    }

    location /media/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_read_timeout 3600s;
    }
}
```

Add HSTS only after the certificate and redirect are validated:

```nginx
add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
```

If the proxy is on another host, replace `127.0.0.1:8080` with the Server's
private address and add that exact proxy CIDR to `LIVEDOCK_TRUSTED_PROXIES`.

## 4. Caddy example

```caddyfile
livedock.example.com {
    encode zstd gzip
    reverse_proxy 127.0.0.1:8080 {
        header_up X-Forwarded-Proto {scheme}
        flush_interval -1
    }
}
```

Caddy obtains and renews the certificate automatically when the DNS record
points to the proxy. Review the Caddy data directory permissions and back it up
if you manage certificates locally.

## 5. Validation

1. `curl -I https://livedock.example.com/login` returns `200` with HSTS after
   it is enabled.
2. The login page loads all CSS/JS from the same origin.
3. A valid login redirects to `/monitor`; an invalid login returns `401` and
   renders a generic error inside the login card.
4. HLS playback works through `/media/hls/...`.
5. WebRTC signaling reaches `/media/whep/...`; media uses UDP `8189`.
6. `LIVEDOCK_TRUSTED_PROXIES` does not trust arbitrary clients.
7. `/internal/` and the MediaMTX Control API are not reachable from the
   internet.
8. Cookies have `Secure`, `HttpOnly` and the expected `SameSite` policy.

## 6. Common mistakes

- Proxying WebRTC media over TCP/HTTP instead of allowing UDP ICE.
- Trusting `X-Forwarded-For` from every source.
- Exposing `8888`, `8889` or `9997` directly.
- Using a self-signed certificate with the managed Android app.
- Enabling HSTS before HTTPS is stable.
- Forgetting to restart the Server after changing `server.env`.
- Putting private hostnames, addresses or certificates in the repository.

## 7. Nginx Proxy Manager setup

Create a Proxy Host for `livedock.example.com`, forward HTTP to the Server on
private port 8080, provision a valid TLS certificate and enable **Force SSL**.
Use the forwarding headers from the Nginx example. Forward `/monitor`,
`/static/`, `/media/hls/` and `/media/whep/` through the same Proxy Host and
honor `Cache-Control: no-store` on private responses. Route ICE and Android RTSP
over the trusted network separately.

### Browser installation

Open `/monitor` over HTTPS. Use **Install LiveDock** in the monitor's advanced
settings or the browser's install menu. On Safari for iPhone and iPad, use
**Share → Add to Home Screen**. The icon opens the authenticated monitor and
prompts for login when the session expires. Browser installation and playback
support are separate. The Web client uses HLS/WebRTC, needs connectivity and
depends on browser/device decoding. Native RTSP, basic kiosk protection and
Android's `FLAG_SECURE` are available in the Android app.

## 8. Resumo em português

- Publique somente HTTPS com certificado válido; RTSP e ICE ficam restritos à
  LAN/VPN.
- O Server escuta em loopback e faz proxy de HLS/WHEP; não exponha `8888`,
  `8889` ou `9997`.
- Configure `LIVEDOCK_SECURE_COOKIES=true` e `LIVEDOCK_TRUSTED_PROXIES` apenas
  com o proxy real.
- Nginx e Caddy são exemplos; qualquer proxy TLS compatível pode ser usado.
- WebRTC usa UDP e não passa pelo proxy HTTP.
- Use `livedock.example.com` como placeholder e mantenha dados reais fora do
  repositório.
- No **Nginx Proxy Manager**, adicione um Proxy Host para
  `livedock.example.com`, encaminhe por HTTP para o endereço que o proxy alcança
  na porta 8080 do Server, emita um certificado válido e ative **Force SSL**.
  Use os cabeçalhos do exemplo Nginx. Mantenha `/monitor`, `/static/`,
  `/media/hls/` e `/media/whep/` na mesma origem e respeite `no-store` em
  respostas privadas. Use `8189/udp` direto para ICE e libere `8554/tcp` apenas
  nas VLANs confiáveis ou VPN do APP Android.

Para Android gerenciado com **HTTPS (HLS)**, basta a porta HTTPS na VLAN dos
visualizadores. Encaminhe `/api/v1/devices/media/hls/` com o cabeçalho
`Authorization` e respeite `Cache-Control: no-store`. O relay RTSP TCP exige
uma porta adicional restrita à LAN confiável ou VPN.
