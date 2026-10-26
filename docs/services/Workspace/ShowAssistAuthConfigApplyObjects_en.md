# ShowAssistAuthConfigApplyObjects

Lists auxiliary authentication target objects.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/assist-auth-config/apply-objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowAssistAuthConfigApplyObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ShowAssistAuthConfigApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
