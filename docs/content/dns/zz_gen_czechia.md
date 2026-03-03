---
title: "Czechia"
date: 2019-03-03T16:39:46+01:00
draft: false
slug: czechia
dnsprovider:
  since:    "v4.X.X"
  code:     "czechia"
  url:      "https://www.czechia.com"
---

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/czechia/czechia.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->


Configuration for [Czechia](https://www.czechia.com).


<!--more-->

- Code: `czechia`
- Since: v4.X.X


Here is an example bash command using the Czechia provider:

```bash
CZECHIA_API_TOKEN=your_api_token lego --dns czechia -d example.com run
```




## Credentials

| Environment Variable Name | Description |
|-----------------------|-------------|
| `CZECHIA_API_TOKEN` | API token for Czechia REST API (sent as AuthorizationToken header) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).


## Additional Configuration

| Environment Variable Name | Description |
|--------------------------------|-------------|
| `CZECHIA_POLLING_INTERVAL` | DNS propagation polling interval (default: 10s) |
| `CZECHIA_PROPAGATION_TIMEOUT` | Maximum waiting time for DNS propagation (default: 2m) |
| `CZECHIA_TTL` | TTL for TXT record (default: 3600) |

The environment variable names can be suffixed by `_FILE` to reference a file instead of a value.
More information [here]({{% ref "dns#configuration-and-credentials" %}}).




## More information

- [API documentation](https://api.czechia.com/swagger/index.html)

<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
<!-- providers/dns/czechia/czechia.toml -->
<!-- THIS DOCUMENTATION IS AUTO-GENERATED. PLEASE DO NOT EDIT. -->
