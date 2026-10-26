# ModifyDomainWebSwitch

Updating Domain Web Switch Or CC Switch

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aad/external/domains/switch`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cc_switch
    required    integer    body    whether to enable cc protection. 0 - on, 1 - off
  --domain_id
    required    string    body    domain id
  --waf_switch
    required    integer    body    whether to enable basic web protection. 0 - on, 1 - off
```

## Examples

```bash
hcloud AAD ModifyDomainWebSwitch/v1 --cli-profile=profileName --project_id=value --cc_switch=1 --domain_id=value --waf_switch=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
