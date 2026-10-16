# BatchDeleteSecurityGroupTags

This API is used to delete multiple tags from a security group at a time.
 The API is idempotent. During tag deletion, if tags to be deleted do not exist, the deletion is considered successful by default. The character set of the tags will not be checked. The tags structure cannot be missing. The key cannot be empty or an empty string.

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/security-groups/{{security_group_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group_id
    required    string    path    Security Group ID
  --action
    required    string    body    Operation
    Value range: delete
  --tags.[N].key
    required    string    body    Tag key.
    The key must be unique for each resource.
  --tags.[N].value
    required    string    body    Tag value
```

## Examples

1. Run `hcloud VPC BatchDeleteSecurityGroupTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchDeleteSecurityGroupTags/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "security_group_id": "value"
  }
}
```

```bash
hcloud VPC BatchDeleteSecurityGroupTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
