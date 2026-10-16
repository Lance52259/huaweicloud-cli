# ShowRouteDetail



Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/routes/5465465465"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/routes/{{route_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --route_id
    required    string    path    Indicates the route ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowRouteDetail --cli-profile=profileName --route_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createTime": 1550954021970,
  "hosts": [],
  "id": "94615b7b-f492-447b-9836-bbd1b5eee3ad",
  "methods": [],
  "paths": [
    "/mocoswebsite"
  ],
  "preserve_host": false,
  "protocols": [
    "https",
    "http"
  ],
  "regex_priority": 0,
  "service": {
    "id": "ada7caaf-f635-4190-8628-66b449e36ec4"
  },
  "strip_path": false,
  "updateTime": 1550954021970
}
```

## Common Error Codes

No built-in error code data for this service.
