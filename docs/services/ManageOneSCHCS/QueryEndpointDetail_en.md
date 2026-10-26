# QueryEndpointDetail

This API is used to query endpoint details.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/endpoints/{{endpoint_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_id
    required    string    path    Endpoint ID.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryEndpointDetail --cli-profile=profileName --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
