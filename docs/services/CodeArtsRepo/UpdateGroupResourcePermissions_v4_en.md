# UpdateGroupResourcePermissions

This API is used to update the code group permission matrix configurations.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/permissions/{{resource_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --resource_id
    required    integer    path    **Definition**
    Resource ID, which is the ID in the data obtained from the API for obtaining the repository group permission resource point list.
    **Default Value**
    N/A
  --data.[N].permissions.[N].enabled
    optional    boolean    body    **Definition**:
    Permission point status
    **Value range**:
    - true: enabled
    - false: disabled
  --data.[N].permissions.[N].permission_id
    optional    integer    body    **Definition**:
    Permission point ID
    **Value range**:
    N/A
  --data.[N].role_id
    optional    string    body    **Definition**:
    Role ID
    **Value range**:
    N/A
  --data.[N].role_name
    optional    string    body    **Definition**:
    Role name
    **Value range**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data": [
      {
        "permissions": [
          {
            "enabled": true,
            "permission_id": 1
          }
        ],
        "role_id": "value",
        "role_name": "value"
      }
    ]
  },
  "path": {
    "group_id": 1,
    "resource_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateGroupResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "",
  "status": 200
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
