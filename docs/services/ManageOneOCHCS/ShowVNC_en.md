# ShowVNC

Query the configuration of VNC domain names from the system.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/regions/{{region_id}}/vnc-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region_id
    required    string    path    In HUAWEI CLOUD Stack scenarios, this parameter indicates the region ID. The value can contain 0 to 32 characters. In NFVI scenarios, this parameter indicates the resource pool ID. The value can contain 0 to 64 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowVNC --cli-profile=profileName --region_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vnc_info": {
    "external": {
      "ip_version": "6",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    },
    "internal": {
      "ip_version": "4",
      "ipv4": "x.x.x.x",
      "is_support": "True"
    }
  }
}
```

## Common Error Codes

No built-in error code data for this service.
