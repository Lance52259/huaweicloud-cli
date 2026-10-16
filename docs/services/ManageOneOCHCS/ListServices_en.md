# ListServices

Query the cloud service list.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID. The value can contain 0 to 64 characters.
  --service_name
    optional    string    query    Indicates the service name, which can be nova, cinder, or neutron. The value can contain 0 to 64 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ListServices --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "services": [
    {
      "description": null,
      "id": "225207e0cf1e4a82ba4258e655a24568",
      "ip": "x.x.x.x",
      "locales": "{\"en_us\":\"Virtual Private Cloud\",\"zh_cn\":\"Virtual Private Cloud\"}",
      "name": "neutron",
      "port": "443",
      "status": "enabled",
      "type": "network"
    }
  ],
  "total": 7
}
```

## Common Error Codes

No built-in error code data for this service.
