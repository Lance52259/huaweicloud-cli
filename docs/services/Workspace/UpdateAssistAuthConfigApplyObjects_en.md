# UpdateAssistAuthConfigApplyObjects

Updates the list of auxiliary authentication target objects.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/assist-auth-config/apply-objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add": [
      {
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER"
      }
    ],
    "delete": [
      {
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
