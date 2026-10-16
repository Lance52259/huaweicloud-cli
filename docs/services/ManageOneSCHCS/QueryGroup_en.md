# QueryGroup

This API is used to query user group information.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v3/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    query    User group name. The length is less than or equal to 64 bytes.
  --domain_id
    optional    string    query    ID of the domain to which a user group belongs
```

## Examples

```bash
hcloud ManageOneSCHCS QueryGroup --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_time": 1482566254983,
      "description": "",
      "domain_id": "ac7197fd67a24dc5850972854729a762",
      "id": "ff74abaeabe34c278a4b7693c7f0dff7",
      "links": {
        "self": "https://sample.domain.com/v3/groups/ff74abaeabe34c278a4b7693c7f0dff7"
      },
      "name": "group123"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://sample.domain.com/v3/groups?domain_id=ac7197fd67a24dc5850972854729a762\u0026name=group123"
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
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action: identity:xxxx",
    "title": "You are not authorized to perform the requested action."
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
