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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
