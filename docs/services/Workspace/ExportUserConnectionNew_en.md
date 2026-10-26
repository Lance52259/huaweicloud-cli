# ExportUserConnectionNew

Exports connection records.
Data within a maximum of 30 days can be exported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/desktops/connections/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --computer_name
    optional    string    query    Computer name, which is included in the OS information.
  --domain
    optional    string    query    Domain name.
  --end_time
    optional    string    query    End time of the query. If this parameter is specified, all login records before the specified time are returned. The time format is **2016-08-20T21:11:11Z**. If the start time is not empty, the start time is optional. The end time must be within the last 30 days.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --language
    optional    string    query    Language of the exported records, which is English by default.
    - **zh_CN**: Chinese
    - **en_US**: English
  --max_e2e_rtt
    optional    integer    query    Queries the maximum E1E latency.
  --min_e2e_rtt
    optional    integer    query    Queries the minimum E1E latency.
  --public_ip
    optional    string    query    Egress IP address of the client.
  --start_time
    optional    string    query    Start time of the query. If this parameter is specified, all login records after the specified time are returned. The time format is **2016-08-20T21:11:11Z**. If the end time is not empty, the start time is optional. The start time must be within the last 30 days.
  --terminal_type
    optional    string    query    OS type of the terminal used to log in to the desktop, for example, Windows 10. Fuzzy search is supported.
  --user_name
    optional    string    query    Username for logging in to the desktop.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportUserConnectionNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserConnectionNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "domain": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "language": "value",
    "max_e2e_rtt": 1,
    "min_e2e_rtt": 1,
    "public_ip": "value",
    "start_time": "value",
    "terminal_type": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportUserConnectionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
