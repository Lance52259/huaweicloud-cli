# QueryServiceList

This API is used to query a service list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --type
    optional    string    query    Service type. The value can be compute, ec2, identity, image, network, or volume.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryServiceList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iamcore_links.com/v3/services?type=compute"
  },
  "services": [
    {
      "description": "Compute service 5",
      "enabled": true,
      "id": "053d21d488d1463c818132d9d08fb617",
      "links": {
        "self": "https://iamcore_links.com/v3/services/053d21d488d1463c818132d9d08fb617"
      },
      "name": "compute5",
      "type": "compute"
    }
  ]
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
