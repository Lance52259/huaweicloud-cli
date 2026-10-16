# UpdateWhitelist

This API is used to update a whitelist. You can enable or disable the whitelist function or change IP addresses in the whitelist.

- Service: ELB (ELB)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/elb/whitelists/{{whitelist_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --whitelist_id
    required    string    path    Specifies the ID of the whitelist to be updated.
  --whitelist.enable_whitelist
    optional    boolean    body    Specifies whether to enable whitelist function for access control. **true**: enabled; **false**: disabled.
  --whitelist.whitelist
    optional    string    body    Specifies the IP addresses in the whitelist. The value can be an IP address, for example, **192.168.10.123**. It can also be a network segment, for example, **192.168.10.1/24**. Separate multiple values with commas (,).
```

## Examples

```bash
hcloud ELB UpdateWhitelist/v2 --cli-profile=profileName --project_id=value --whitelist_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  whitelist.id
    string    Specifies the whitelist ID.
  whitelist.tenant_id
    string    Specifies the ID of the project where the whitelist is used.
  whitelist.listener_id
    string    Specifies the ID of the listener to which the whitelist is added.
  whitelist.enable_whitelist
    boolean    Specifies whether to enable whitelist function for access control. **true**: enabled; **false**: disabled.
  whitelist.whitelist
    string    Specifies the IP addresses in the whitelist. The value can be an IP address, for example, **192.168.10.123**. It can also be a network segment, for example, **192.168.10.1/24**. Separate multiple values with commas (,).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "whitelist": {
    "enable_whitelist": true,
    "id": "eabfefa3fd1740a88a47ad98e132d238",
    "listener_id": "eabfefa3fd1740a88a47ad98e132d238",
    "tenant_id": "eabfefa3fd1740a88a47ad98e132d238",
    "whitelist": "192.168.11.1,192.168.0.1/24,192.168.201.18/8,100.164.0.1/24"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
