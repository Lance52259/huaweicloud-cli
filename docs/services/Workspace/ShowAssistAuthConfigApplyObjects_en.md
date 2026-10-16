# ShowAssistAuthConfigApplyObjects

Lists auxiliary authentication target objects.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/assist-auth-config/apply-objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned login records for pagination query. The value ranges from 0 to 1,000. The default value is **100**.
  --object_name
    optional    string    query    Object name.
  --object_type
    optional    string    query    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
```

## Examples

1. Run `hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "object_name": "value",
    "object_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud Workspace ShowAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  objects.[N].object_type
    string    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
  objects.[N].object_id
    string    User ID or user group ID.
  objects.[N].object_name
    string    Username or user group name.
  total_count
    integer    Total number of users and user groups that meet the conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objects": [
    {
      "object_id": "object_id",
      "object_name": "xxxxxx",
      "object_type": "USER"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
