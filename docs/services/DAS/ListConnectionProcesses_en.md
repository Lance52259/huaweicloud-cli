# ListConnectionProcesses

Query instance sessions

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-process-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --command
    optional    string    query    Specify command
  --cur_page
    optional    string    query    Page number
  --db
    optional    string    query    Specify Database
  --hide_sys
    optional    boolean    query    Whether to filter system sessions
  --host
    optional    string    query    Specify access source
  --keywords
    optional    string    query    Fuzzy search condition
  --node_id
    optional    string    query    Node ID
  --node_role
    optional    string    query    Node type
  --order
    optional    string    query    Sort order
  --order_by
    optional    string    query    Select sort column
  --per_page
    optional    string    query    Number of records per page
  --show_all
    optional    boolean    query    Whether to show all
  --show_no_pid
    optional    boolean    query    Whether to show sessions without backend process
  --state
    optional    string    query    Specify Status
  --time
    optional    string    query    Specify slow sql threshold
  --user
    optional    string    query    Specify User
```

## Examples

1. Run `hcloud DAS ListConnectionProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListConnectionProcesses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connection_id": "value",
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

```bash
hcloud DAS ListConnectionProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  process_info_list.[N].id
    string    Session ID
  process_info_list.[N].user
    string    User
  process_info_list.[N].host
    string    IP and port of the connection database
  process_info_list.[N].db
    string    Database
  process_info_list.[N].command
    string    Currently executing command
  process_info_list.[N].time
    string    Session runtime
  process_info_list.[N].state
    string    Execution status
  process_info_list.[N].info
    string    Executed SQL
  process_info_list.[N].trx_duration
    string    Transaction duration
  total
    integer    Total session count filtered by conditions
  user_info_list.[N]
    array<string>    User list
  db_info_list.[N]
    array<string>    Database list
  host_info_list.[N]
    array<string>    Source IP list
  state_info_list.[N]
    array<string>    Status info list
  command_info_list.[N]
    array<string>    Command list
  session_exec_time
    object    Session execution time ratio
  idle_session
    integer    Idle session count
  active_session
    integer    Running session count
  summary.[N].key
    string    Summary parameter name
  summary.[N].value
    integer    Summary parameter value
  user_stats.[N].key
    string    Statistic item name
  user_stats.[N].value
    string    Statistic item value
  user_stats.[N].active_count
    integer    Active count
  user_stats.[N].total_count
    integer    Total count
  host_stats.[N].key
    string    Statistic item name
  host_stats.[N].value
    string    Statistic item value
  host_stats.[N].active_count
    integer    Active count
  host_stats.[N].total_count
    integer    Total count
  db_stats.[N].key
    string    Statistic item name
  db_stats.[N].value
    string    Statistic item value
  db_stats.[N].active_count
    integer    Active count
  db_stats.[N].total_count
    integer    Total count
  show_version_support_message
    boolean    Whether to show version support Information
  show_warn_message
    boolean    Whether warning Information
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
