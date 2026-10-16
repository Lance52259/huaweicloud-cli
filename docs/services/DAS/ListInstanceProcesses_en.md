# ListInstanceProcesses

query process list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/query-process-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS ListInstanceProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceProcesses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DAS ListInstanceProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
