# QueryEndpointList

This API is used to query an endpoint list and provides a service access portal.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/endpoints`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --interface
    optional    string    query    Plane to which an endpoint belongs. The value can be public, internal, or admin.
  --service_id
    optional    string    query    Servie ID.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryEndpointList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "enabled": true,
      "id": "162277d696f54cf592f19b569f85d158",
      "interface": "public",
      "links": {
        "self": "https://iamcore_links.com/v3/endpoints/162277d696f54cf592f19b569f85d158"
      },
      "region": null,
      "region_id": null,
      "service_id": "053d21d488d1463c818132d9d08fb617",
      "url": "https://10.185.190.104:7443/v3"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iamcore_links.com/v3/endpoints?service_id=053d21d488d1463c818132d9d08fb617\u0026interface=public"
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
