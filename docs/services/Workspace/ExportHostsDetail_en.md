# ExportHostsDetail

Exporting Details About the Workspace Host List

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hosts/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportHostsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportHostsDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportHostsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
