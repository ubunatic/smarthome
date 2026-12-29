# Let's Encrypt (IP-Projects)

Gets and renews a certificate for a domain whose DNS is hosted at
[IP-Projects](https://www.ip-projects.de), using the DNS challenge. No open
ports are needed. The certificate is written to `/ssl/fullchain.pem` and
`/ssl/privkey.pem`. Starting the app accepts the Let's Encrypt terms of service.

## Configuration

| Option | Meaning |
|---|---|
| `email` | address for your Let's Encrypt account |
| `domain` | host name of your Home Assistant |
| `acme_api_key` | ACME API key from the IP-Projects customer portal |
| `propagation_seconds` | wait after creating the DNS record |
| `staging` | practice run against the Let's Encrypt test server; `/ssl` stays unchanged |

## Use

1. Start with `staging` on and check the log.
2. Turn `staging` off and restart the app. Once it has installed the
   certificate, it restarts Home Assistant.
3. In Settings > System > Network > HTTP server, set the two files and port 443.
   Home Assistant restarts. Open it over HTTPS and confirm the settings within
   5 minutes, or they are reverted.
4. Leave the app running, with **Start on boot** on. It checks when it starts
   and every night at 03:00, and renews when less than a third of the lifetime
   is left. No automations are needed.

After installing a new certificate the app restarts Home Assistant, which only
loads certificates when it starts. If renewal fails, a notification appears in
Home Assistant. It does not warn you if the app itself is stopped.

### Updating from 0.1.0

Turn **Start on boot** on and start the app; it restarts Home Assistant once.
Delete any automations that restart this app or Home Assistant for renewal.

## Command line

    go install codeberg.org/ubunatic/smarthome/ha-cert@latest
    ha-cert -h

The configuration file is JSON with the option names above.
