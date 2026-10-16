# UpdateAssistAuthConfigApplyObjects

Updates the list of auxiliary authentication target objects.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/assist-auth-config/apply-objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --add.[N].object_id
    optional    string    body    User ID or user group ID.
  --add.[N].object_name
    optional    string    body    Username or user group name.
  --add.[N].object_type
    optional    string    body    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
  --delete.[N].object_id
    optional    string    body    User ID or user group ID.
  --delete.[N].object_name
    optional    string    body    Username or user group name.
  --delete.[N].object_type
    optional    string    body    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
```

## Examples

1. Run `hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ],
    "delete": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
