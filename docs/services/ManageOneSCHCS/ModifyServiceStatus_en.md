# ModifyServiceStatus

Modify the display or hiding of services in the custom service directory.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X PUT "https://{endpoint}/rest/product/v3.0/services/status/ecs"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/product/v3.0/services/status/{{service_type}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_type
    required    string    path    endpoint ID
  --status
    required    boolean    body    Modify the service status, true to show, false to hide
  --vdc_id
    optional    string    body    vdc id.
```

## Examples

```bash
hcloud ManageOneSCHCS ModifyServiceStatus --cli-profile=profileName --service_type=value --status=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
