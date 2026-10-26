# ListAppGroup

Queries created application groups by name or authorization type.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    optional    string    query    Application group ID.
  --app_server_group_id
    optional    string    query    Application server group ID.
  --app_type
    optional    string    query    Application group type:
    **SESSION_DESKTOP_APP**: session desktop application
    **COMMON_APP**: common application
  --authorization_type
    optional    string    query    Permissions granted to:
    **APP**: applications
    **APP_GROUP**: application groups
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Application group name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListAppGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListAppGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_group_id": "value",
    "app_server_group_id": "value",
    "app_type": "value",
    "authorization_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListAppGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N]
    array<string>    Application group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "items": [
    {
      "app_count": 0,
      "app_server_group_id": "",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-06T14:14:02.246Z",
      "description": "Open test for APIs.",
      "id": "575772274859184145",
      "name": "Open Test for the API for Creating an Application Group",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    },
    {
      "app_count": 1,
      "app_server_group_id": "cb5a5079-67cb-45f6-9e4a-e489f3d821d6",
      "app_server_group_name": "lmn-530test-Do not delete.",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-05T03:43:24.806Z",
      "description": "",
      "id": "573743978327834676",
      "name": "lmn",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    },
    {
      "app_count": 14,
      "app_server_group_id": "a0890780-7ef2-4aaf-b56d-b25fb53b717e",
      "app_server_group_name": "Nas",
      "app_type": "COMMON_APP",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-04-28T07:17:03.085Z",
      "description": "",
      "id": "561707361090142208",
      "name": "tmp",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
