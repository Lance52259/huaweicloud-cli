# ListInstanceProcesses

query process list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/query-process-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --command
    optional    string    query    command
  --cur_page
    optional    integer    query    Page number
  --db
    optional    string    query    database
  --engine_type
    optional    string    query    database engine type
  --host
    optional    string    query    access source IP
  --keywords
    optional    string    query    fuzzy search condition
  --network_type
    optional    string    query    database source type
  --node_id
    optional    string    query    Node ID
  --order
    optional    string    query    sorting method (asc/desc)
  --order_by
    optional    string    query    Sort field
  --per_page
    optional    integer    query    Number of records per page
  --state
    optional    string    query    status
  --user
    optional    string    query    username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListInstanceProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceProcesses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "command": "value",
    "cur_page": 1,
    "db": "value",
    "engine_type": "value",
    "host": "value",
    "keywords": "value",
    "network_type": "value",
    "node_id": "value",
    "order": "value",
    "order_by": "value",
    "per_page": 1,
    "state": "value",
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListInstanceProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_sync_time
    integer    synchronization time
  total
    integer    Total count
  data.[N]
    array<object>    data list
  user_info_list.[N]
    array<string>    user list
  db_info_list.[N]
    array<string>    database list
  host_info_list.[N]
    array<string>    source IP list
  state_info_list.[N]
    array<string>    status list
  command_info_list.[N]
    array<string>    command list
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
