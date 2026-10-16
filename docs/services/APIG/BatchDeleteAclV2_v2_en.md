# BatchDeleteAclV2

This API is used to delete multiple access control policies.

Access control policies bound to APIs cannot be deleted.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/acls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --action
    required    string    query    The value must be delete.
  --acls.[N]
    optional    array<string>    body    IDs of the access control policies to be deleted.
```

## Examples

1. Run `hcloud APIG BatchDeleteAclV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG BatchDeleteAclV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "acls": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud APIG BatchDeleteAclV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "acl_id": "7eb619ecf2a24943b099833cd24a01ba",
      "acl_name": "acl_demo",
      "error_code": "APIG.3447",
      "error_msg": "The access control policy has been bound to APIs"
    }
  ],
  "success_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \\\"delete\\\""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
