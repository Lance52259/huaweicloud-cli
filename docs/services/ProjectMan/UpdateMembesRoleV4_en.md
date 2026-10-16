# UpdateMembesRoleV4

Update the role of a member in the project.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/members/role`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --role_id
    required    integer    body    Member Role,
    -1: project creator,
    3 project manager,
    4 developers,
    5 test manager,
    6 test personnel,
    7 participant,
    8 viewer,
    9 O&M manager
  --user_ids.[N]
    required    array<string>    body    Specifies the user ID.
```

## Examples

1. Run `hcloud ProjectMan UpdateMembesRoleV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UpdateMembesRoleV4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "role_id": 1,
    "user_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateMembesRoleV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
