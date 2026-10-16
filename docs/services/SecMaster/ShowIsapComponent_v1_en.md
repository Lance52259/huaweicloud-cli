# ShowIsapComponent

This API is used to display component details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --component_id
    required    string    path    Component ID.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. Run `hcloud SecMaster ShowIsapComponent/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowIsapComponent/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ShowIsapComponent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  component_id
    string    Component ID.
  component_name
    string    Component name.
  create_time
    integer    Millisecond timestamp.
  description
    string    Description.
  history_version
    string    Historical versions.
  maintainer
    string    Retain.
  time_zone
    string    Time zone.
  update_time
    integer    Millisecond timestamp.
  upgrade
    string    **Definition**
    Upgrade.
    - **NEED_UPGRADE**: It needs to be upgraded.
    - **UPGRADING**: It is being upgraded.
    - **SUCCESS_UPGRADE**: It is upgraded successfully.
    - **FAIL_UPGRADE**: It fails to be upgraded.
    
    **Constraints**
    N/A
    **Range**
    - NEED_UPGRADE
    - UPGRADING
    - SUCCESS_UPGRADE
    - FAIL_UPGRADE
    
    **Default Value**
    N/A
  upgrade_fail_message
    string    Update failure message.
  version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "component_id": "1603635xxx1444",
  "component_name": "logstash",
  "create_time": 1671171503419,
  "description": "Logstash is an engine.",
  "history_version": "",
  "maintainer": "system",
  "time_zone": "",
  "update_time": 1671171503419,
  "upgrade": "NEED_UPGRADE",
  "upgrade_fail_message": "",
  "version": "1.0.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
