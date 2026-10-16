# ExportHostsDetail

Exporting Details About the Workspace Host List

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hosts/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --language
    required    string    query    Language.
    
    - **zh_CN**: Chinese.
    - **en_US**: English.
  --availability_zone
    optional    string    query    Workspace host region.
  --changes_since
    optional    string    query    Filters dedicated hosts whose status changes after a specified time.
    The date and timestamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm.
    If the *hh:mm* value is included, the time zone is returned as the UTC offset, for example, **2015-08-27T09:49:58-05:00**. If you omit the time zone, the UTC time zone is assumed.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --host_id
    optional    string    query    Workspace host ID.
  --host_type
    optional    string    query    Type.
  --host_type_name
    optional    string    query    Name of the Workspace host type.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --marker
    optional    string    query    ID of the last record on the previous page. This parameter does not take effect when it is used together with **offset**.
  --name
    optional    string    query    Workspace host name.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **instance_total**: total number of instances on Workspace computers.
    - **available_vcpus**: number of available vCPU cores on Workspace computers.
    - **available_memory**: available memory size on Workspace computers.
  --sort_type
    optional    string    query    Sorting type, which defaults to ascending order. This parameter must be used together with **sort_field**.
    - **ASC**: ascending order.
    - **DESC**: descending order.
  --state
    optional    string    query    Workspace host status. The value can be **available**, **fault**, or **released**.
```

## Examples

1. Run `hcloud Workspace ExportHostsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportHostsDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes_since": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_type": "value",
    "host_type_name": "value",
    "language": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "state": "value"
  }
}
```

```bash
hcloud Workspace ExportHostsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
