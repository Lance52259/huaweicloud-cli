# ListDesktopVersion

Lists desktops by agent version, OS type, desktop name, and username. The query supports pagination.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/list-by-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ListDesktopVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ListDesktopVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
