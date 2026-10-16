# ListDeadLockDetail

List Deadlock details

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-detail-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --cur_page
    required    integer    query    Page number
  --db_name
    required    string    query    Database name
  --end_time
    required    integer    query    End timestamp ms
  --per_page
    required    integer    query    Number of records per page
  --start_time
    required    integer    query    Start timestamp ms
```

## Examples

1. Run `hcloud DAS ListDeadLockDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListDeadLockDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "db_name": "value",
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ListDeadLockDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  detail_list.[N].dead_lock_id
    string    Deadlock ID
  detail_list.[N].last_tran_started
    string    Transaction start time
  detail_list.[N].spid
    string    Service process ID
  detail_list.[N].is_victim
    boolean    Whether this session has been terminated
  detail_list.[N].log_used
    integer    Log space used by the task
  detail_list.[N].lock_mode
    string    Lock mode（S,X,U）
  detail_list.[N].wait_resource_desc
    string    Details of resources being waited on
  detail_list.[N].object_owned
    string    Locked objects
  detail_list.[N].object_requested
    string    Requested locked object
  detail_list.[N].wait_resource
    string    Waiting resource name
  detail_list.[N].host_name
    string    Host name
  detail_list.[N].login_name
    string    Status
  detail_list.[N].status
    string    Details of resources being waited on
  detail_list.[N].client_app
    string    Client
  detail_list.[N].sql
    string    SQL
  detail_list.[N].db_id
    string    Database ID
  detail_list.[N].db_name
    string    Database name
  detail_list.[N].sub_detail_list.[N].last_tran_started
    string    Transaction start time
  detail_list.[N].sub_detail_list.[N].spid
    string    Service process ID
  detail_list.[N].sub_detail_list.[N].is_victim
    boolean    Whether this session has been terminated
  detail_list.[N].sub_detail_list.[N].log_used
    integer    Log space used by the task
  detail_list.[N].sub_detail_list.[N].lock_mode
    string    Lock mode（S,X,U）
  detail_list.[N].sub_detail_list.[N].wait_resource_desc
    string    Details of resources being waited on
  detail_list.[N].sub_detail_list.[N].object_owned
    string    Locked objects
  detail_list.[N].sub_detail_list.[N].object_requested
    string    Requested locked object
  detail_list.[N].sub_detail_list.[N].wait_resource
    string    Waiting resource name
  detail_list.[N].sub_detail_list.[N].host_name
    string    Host name
  detail_list.[N].sub_detail_list.[N].login_name
    string    Status
  detail_list.[N].sub_detail_list.[N].status
    string    Details of resources being waited on
  detail_list.[N].sub_detail_list.[N].client_app
    string    Client
  detail_list.[N].sub_detail_list.[N].sql
    string    SQL
  detail_list.[N].sub_detail_list.[N].db_id
    string    Database ID
  detail_list.[N].sub_detail_list.[N].db_name
    string    Database name
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
