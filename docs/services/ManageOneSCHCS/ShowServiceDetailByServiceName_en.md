# ShowServiceDetailByServiceName

Modify service catalogs.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/services/vpn"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/services/{{service_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_name
    required    string    path    Indicates the service name.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowServiceDetailByServiceName --cli-profile=profileName --service_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connect_timeout": 60000,
  "context_path": "/aaa",
  "create_time": 1550928712664,
  "host": null,
  "id": "31faf634-6ba0-440d-b07a-13ba4cb79205",
  "name": "aaa",
  "path": null,
  "port": 0,
  "protocol": null,
  "read_timeout": 60000,
  "retries": 0,
  "update_time": 1550928712664,
  "write_timeout": 60000
}
```

## Common Error Codes

No built-in error code data for this service.
