### caddy: a contemporary web server
focuses on security and performance, offers automatic TLS certificate management, easiliy implement HTTPS, takes advantage of Go's concurrency model and os project with enterprise-grade support.

Let's Encrypt: nonprofit certificate authority, more than half of all websites on the internet.
uses Automated Certificate Management Environment (ACME)
caddy works like nginx, between web clients and web services
can run reverse proxy

for config, create a go module for TOML configuration adapter
Caddy uses JSON as its native configuration format, and it exposes
an API on localhost port 2019 that allows you to post JSON to change its
configuration. The configuration changes take immediate effect. But since
JSON isn’t an ideal configuration format, Caddy makes use of configuration
adapters. Configuration adapters translate configuration files from more
configuration-friendly formats, like TOML, to JSON.
