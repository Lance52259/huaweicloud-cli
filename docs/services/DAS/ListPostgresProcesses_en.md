# ListPostgresProcesses

PostgreSQL Query Process List

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/pg/query-process-list`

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
    optional    string    query    Page number
  --db
    optional    string    query    database
  --hide_sys
    optional    boolean    query    whether to filter system sessions
  --host
    optional    string    query    access source IP
  --keywords
    optional    string    query    fuzzy search condition
  --node_id
    optional    string    query    Node ID
  --node_role
    optional    string    query    node type
  --order
    optional    string    query    sorting method (asc/desc)
  --order_by
    optional    string    query    Sort field
  --per_page
    optional    string    query    Number of records per page
  --show_all
    optional    boolean    query    whether to display all
  --show_no_pid
    optional    boolean    query    whether to display sessions without background processes
  --state
    optional    string    query    status
  --time
    optional    string    query    specified slow SQL threshold
  --user
    optional    string    query    username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListPostgresProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListPostgresProcesses --skeleton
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
    "cur_page": "value",
    "db": "value",
    "hide_sys": true,
    "host": "value",
    "keywords": "value",
    "node_id": "value",
    "node_role": "value",
    "order": "value",
    "order_by": "value",
    "per_page": "value",
    "show_all": true,
    "show_no_pid": true,
    "state": "value",
    "time": "value",
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListPostgresProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  process_info_list.[N].id
    string    Session ID
  process_info_list.[N].user
    string    user
  process_info_list.[N].host
    string    IP and port of the connected database
  process_info_list.[N].db
    string    database
  process_info_list.[N].command
    string    currently executing command
  process_info_list.[N].time
    string    session runtime
  process_info_list.[N].state
    string    execution status
  process_info_list.[N].info
    string    executed SQL
  process_info_list.[N].trx_duration
    string    transaction duration
  total
    integer    Total count
  user_info_list.[N]
    array<string>    user information list
  db_info_list.[N]
    array<string>    database information list
  host_info_list.[N]
    array<string>    host information list
  state_info_list.[N]
    array<string>    status information list
  command_info_list.[N]
    array<string>    command information list
  session_exec_time
    object    session execution time ratio
  idle_session
    integer    idle session count
  active_session
    integer    running session count
  summary.[N].key
    string    parameter name
  summary.[N].value
    integer    parameter value
  user_stats.[N].key
    string    parameter name
  user_stats.[N].value
    string    parameter value
  user_stats.[N].active_count
    integer    active count
  user_stats.[N].total_count
    integer    Total count
  host_stats.[N].key
    string    parameter name
  host_stats.[N].value
    string    parameter value
  host_stats.[N].active_count
    integer    active count
  host_stats.[N].total_count
    integer    Total count
  db_stats.[N].key
    string    parameter name
  db_stats.[N].value
    string    parameter value
  db_stats.[N].active_count
    integer    active count
  db_stats.[N].total_count
    integer    Total count
  show_version_support_message
    boolean    whether to display version support information
  show_warn_message
    boolean    whether to display alarm information
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
