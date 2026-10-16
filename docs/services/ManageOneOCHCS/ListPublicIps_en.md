# ListPublicIps

Query public IP addresses.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/publicip-pools`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ManageOneOCHCS ListPublicIps --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip_pools": [
    {
      "ip_version": "4",
      "ipv4_end": "x.x.x.x",
      "ipv4_start": "x.x.x.x"
    },
    {
      "ip_version": "6",
      "ipv4_end": "x.x.x.x",
      "ipv4_start": "x.x.x.x"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
