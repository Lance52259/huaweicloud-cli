# ExportDesktopListNew

Exports the desktop list to an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/desktops/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --language
    required    string    query    Language.
    
    - **zh_CN**: Chinese
    - **en_US**: English
  --charge_mode
    optional    string    query    Billing mode. The value can be **0** (monthly) or **1** (pay-per-use).
  --computer_name
    optional    string    query    Desktop name.
  --computer_names
    optional    array<string>    query    Desktop name list.
  --connection_status_version
    optional    string    query    Version of the connection status. The default value is **OLD**.
    - **NEW**: new version
    - **OLD**: old version
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_ip
    optional    string    query    Desktop IP address.
  --desktop_type
    optional    string    query    Desktop type. If this parameter is left empty, all desktops are queried.
    - **DEDICATED**: common desktops, including exclusive desktops and dedicated desktops.
    - **POOLED**: pooled desktop, that is, desktop in a desktop pool.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --image_id
    optional    string    query    Image ID.
  --in_maintenance_mode
    optional    boolean    query    Filters by maintenance mode.
  --include_pool
    optional    boolean    query    Whether to export only pooled desktops.
    - **true**: Only desktops in desktop pools are exported. In this case, you can use the **pool_name**, **pool_type**, and **pool_in_maintenance_mode** parameters to filter desktops in the desktop pools.
    - **false**: Only common desktops are exported. Other filtering parameters, such as **pool_name**, **pool_type**, and **pool_in_maintenance_mode**, are ignored.
  --pool_enterprise_project_id
    optional    string    query    Filters desktop pools by enterprise project ID.
  --pool_id
    optional    string    query    Desktop pool ID. Use commas (,) to separate multiple desktop pool IDs.
  --pool_in_maintenance_mode
    optional    boolean    query    Filtering by maintenance status.
  --pool_name
    optional    string    query    Desktop pool name.
  --pool_type
    optional    string    query    Desktop pool type. The options are **DYNAMIC** (dynamic pool) and **STATIC** (static pool).
  --sort_field
    optional    string    query    Sorting field name, which must be used together with the sort_type field.
    - created: indicates the creation time.
    - computer_name: desktop name.
  --sort_type
    optional    string    query    Sorting type. The default value is ascending. This parameter must be used together with sort_field.
    - ASC ascending order.
    - DESC: descending order.
  --status
    optional    string    query    Desktop status.
    
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **ERROR**: abnormal
    - **HIBERNATED**: hibernated
  --subnet_id
    optional    string    query    Subnet ID of the desktop.
  --tag
    optional    string    query    Desktop tag. A tag key and value are connected by an equal sign (=).
  --user_attached
    optional    boolean    query    Whether a desktop is assigned to a user.
  --user_names
    optional    array<string>    query    Desktop user. Up to 100 users can be filtered in batches.
  --without_any_tag
    optional    boolean    query    Whether to filter desktops without tags. If this parameter is set to **true**, only desktops without any tags are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportDesktopListNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportDesktopListNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "connection_status_version": "value",
    "desktop_id": "value",
    "desktop_ip": "value",
    "desktop_type": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "include_pool": true,
    "language": "value",
    "pool_enterprise_project_id": "value",
    "pool_id": "value",
    "pool_in_maintenance_mode": true,
    "pool_name": "value",
    "pool_type": "value",
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_names": [
      "value1"
    ],
    "without_any_tag": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportDesktopListNew --cli-profile=profileName --cli-jsonInput=request.json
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
