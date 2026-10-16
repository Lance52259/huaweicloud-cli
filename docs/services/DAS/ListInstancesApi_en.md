# ListInstancesApi

get instance list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/get-instance-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cur_page
    optional    integer    body    page number
  --engine_type
    optional    string    body    database engine type
  --engine_version
    optional    string    body    Instance version
  --instance_status
    optional    string    body    instance status
  --instance_type
    optional    string    body    instance type
  --page_size
    optional    integer    body    page size
  --transaction_flag
    optional    boolean    body    whether historical transaction is enabled
```

## Examples

1. Run `hcloud DAS ListInstancesApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstancesApi --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cur_page": 1,
    "engine_type": "value",
    "engine_version": "value",
    "instance_status": "value",
    "instance_type": "value",
    "page_size": 1,
    "transaction_flag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListInstancesApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_infos.[N].instance_id
    string    Instance ID
  instance_infos.[N].instance_name
    string    instance name
  instance_infos.[N].instance_status
    string    instance status
  instance_infos.[N].version
    string    instance version number
  instance_infos.[N].engine_type
    string    Engine type
  instance_infos.[N].ip
    string    client IP
  instance_infos.[N].port
    integer    client port number
  instance_infos.[N].cpu
    integer    instance CPU cores
  instance_infos.[N].mem
    integer    instance memory size
  instance_infos.[N].login_flag
    boolean    whether instance login is enabled
  instance_infos.[N].slow_sql_flag
    boolean    whether slow SQL is enabled
  instance_infos.[N].dead_lock_flag
    boolean    whether deadlock analysis is enabled
  instance_infos.[N].lock_blocking_flag
    boolean    whether lock blocking is enabled
  instance_infos.[N].charge_flag
    boolean    whether the current instance is billed
  instance_infos.[N].instance_type
    string    instance type
  instance_infos.[N].full_sql_flag
    boolean    whether full SQL is enabled
  total_count
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_infos": [
    {
      "charge_flag": true,
      "cpu": 0,
      "dead_lock_flag": true,
      "engine_type": "string",
      "full_sql_flag": true,
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "instance_type": "string",
      "ip": "string",
      "lock_blocking_flag": true,
      "login_flag": true,
      "mem": 0,
      "port": 0,
      "slow_sql_flag": true,
      "version": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
