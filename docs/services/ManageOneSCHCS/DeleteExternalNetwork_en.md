# DeleteExternalNetwork

Delete an external network.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --network_id
    required    string    path    Indicates the external network ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteExternalNetwork --cli-profile=profileName --network_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
