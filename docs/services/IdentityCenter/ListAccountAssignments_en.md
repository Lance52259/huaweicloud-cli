# ListAccountAssignments

This API is used to list the users or groups associated with a specified account and a specified permission set. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/account-assignments`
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
  --account_id
    required    string    query    The identifier of the account from which to list the assignments.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
  --permission_set_id
    optional    string    query    The identifier of the permission set from which to list assignments.
```

## Examples

1. Run `hcloud IdentityCenter ListAccountAssignments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListAccountAssignments --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value",
    "permission_set_id": "value"
  }
}
```

```bash
hcloud IdentityCenter ListAccountAssignments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_assignments": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "permission_set_id": "ps-8603aaaaaaaa14bd",
      "principal_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
      "principal_type": "USER"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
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
