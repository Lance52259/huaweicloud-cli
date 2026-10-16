# QueryEndpointDetail

This API is used to query endpoint details.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/endpoints/{{endpoint_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Endpoint ID.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryEndpointDetail --cli-profile=profileName --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint": {
    "enabled": true,
    "id": "62ea3602f8ee42b1825956473f5295a8",
    "interface": "public",
    "links": {
      "self": "{ip}/v3/endpoints/62ea3602f8ee42b1825956473f5295a8"
    },
    "region": "region_name",
    "region_id": "region_id",
    "service_id": "5a4ed456d228428c800ed2b67b4363a7",
    "url": "https://{ip}:7443/v2/"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_msg": "404 Route Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
