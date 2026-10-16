# ShowConnectionDetail

query instance connection details

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
```

## Examples

```bash
hcloud DAS ShowConnectionDetail --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  das_conn_info.connection_id
    string    Connection ID
  das_conn_info.instance_id
    string    Instance ID
  das_conn_info.instance_name
    string    instance name
  das_conn_info.network_type
    string    database source type
  das_conn_info.engine_type
    string    database engine type
  das_conn_info.datastore_version
    string    database version
  das_conn_info.user_name
    string    username
  das_conn_info.database_name
    string    Database name
  das_conn_info.is_save_password
    boolean    whether to save password
  das_conn_info.ip_address
    string    IP address
  das_conn_info.port
    integer    port number
  das_conn_info.remarks
    string    remark
  das_conn_info.instance_type
    string    instance type
  das_conn_info.create_at
    integer    connection creation time
  das_conn_info.status
    string    status
  das_conn_info.sql_record_flag
    boolean    SQL record switch
  das_conn_info.conn_share_type
    string    connection type
  das_conn_info.shared_count
    integer    shared user count
  das_conn_info.service_type
    string    service type
  das_conn_info.shared_user_name
    string    sharer name
  das_conn_info.shared_user_id
    string    sharer ID
  das_conn_info.expired_time
    integer    shared expiration time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
