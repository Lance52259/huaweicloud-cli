# ListPermissionSets

This API is used to list permission sets of a specified instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/permission-sets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
  --name
    optional    string    query    Permission set name.
  --permission_set_id
    optional    string    query    Globally unique ID of a permission set.
  --permission_urn
    optional    string    query    Global unique URN of a permission set.
```

## Examples

1. Run `hcloud IdentityCenter ListPermissionSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListPermissionSets --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "permission_set_id": "value",
    "permission_urn": "value"
  }
}
```

```bash
hcloud IdentityCenter ListPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "permission_sets": [
    {
      "created_date": 1754290229613,
      "description": "",
      "name": "admin",
      "permission_set_id": "ps-15d767962xxxxx",
      "permission_urn": "IdentityCenter::9ec6f4f5dd28485cxxxxx:permissionSet:ins-def093a6dd69fa62/ps-15d76796xxxxxx",
      "relay_state": "",
      "session_duration": "PT1H"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
