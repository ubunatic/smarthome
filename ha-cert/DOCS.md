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
2. Turn `staging` off and start again.
3. In Settings > System > Network > HTTP server, set the two files and port 443.
   Home Assistant restarts. Open it over HTTPS and confirm the settings within
   5 minutes, or they are reverted.
4. Renewal needs two automations:
   - Restart this app every night. It renews when less than a third of the
     lifetime is left.
   - Restart Home Assistant once a week, because it only loads the certificate
     when it starts.
5. A failed renewal only shows in this app's log, and Let's Encrypt sends no
   expiry emails. Add the **Certificate Expiry** integration for your host and
   port 443, with an automation that notifies you below 14 days.

## Command line

    go install codeberg.org/ubunatic/smarthome/ha-cert@latest
    ha-cert -h

The configuration file is JSON with the option names above.
