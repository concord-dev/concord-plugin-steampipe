# concord-plugin-steampipe

Concord plugin wrapping [Steampipe](https://steampipe.io) — query 140+ SaaS
and cloud APIs as SQL tables.

## Evidence types

- `steampipe_query` — runs the `query:` param via `steampipe query --output json`

## Requires

The `steampipe` CLI on `PATH`, plus the relevant Steampipe plugins installed for the
data sources you query (e.g. `steampipe plugin install aws`).

## Optional env

- `CONCORD_STEAMPIPE_BIN` — override the binary path
- `CONCORD_STEAMPIPE_WORKSPACE` — Steampipe workspace dir

## Install

```sh
make install
```
