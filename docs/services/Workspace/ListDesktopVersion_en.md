# ListDesktopVersion

Lists desktops by agent version, OS type, desktop name, and username. The query supports pagination.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/list-by-version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_version
    required    string    query    Desktop agent version (exact match).
  --os_type
    required    string    query    Desktop OS type.
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_name
    optional    string    query    Desktop name (fuzzy match is supported).
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --username
    optional    string    query    Username (fuzzy match is supported).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktops.[N].desktop_id
    string    Desktop ID.
  desktops.[N].sid
    string    Desktop SID.
  desktops.[N].desktop_name
    string    Desktop name.
  desktops.[N].username
    string    Username.
  desktops.[N].status
    string    Desktop status.
  desktops.[N].task_status
    string    Status of the desktop task.
  total_count
    integer    Total quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktops": [
    {
      "desktop_id": "desktop-id-001",
      "desktop_name": "Office-Desktop-01",
      "sid": "desktop-001",
      "status": "ACTIVE",
      "task_status": "",
      "username": "user01"
    },
    {
      "desktop_id": "desktop-id-002",
      "desktop_name": "Office-Desktop-02",
      "sid": "desktop-001",
      "status": "ACTIVE",
      "task_status": "",
      "username": "user02"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
