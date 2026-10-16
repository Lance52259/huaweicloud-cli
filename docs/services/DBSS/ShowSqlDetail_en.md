# ShowSqlDetail

Obtaining Details About a Specified SQL Statement

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/{{instance_id}}/sqls/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**:
    SQL statement ID. You can obtain the value from the interface ID field in the SQL list.
    ** Restrictions**:
    N/A
    **Range**:
    The value obtained through the SQL list query interface is used.
    ** Default value**:
    N/A
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS ShowSqlDetail --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sql.audit_result
    string    Audit results
  sql.client_port
    integer    Client port
  sql.client_ip
    string    Client IP address
  sql.client_mac
    string    Client MAC address
  sql.client_name
    string    Client name
  sql.client_os_name
    string    Host name of the client system
  sql.client_os_user
    string    Username of the client OS
  sql.client_port_str
    string    Client port character
  sql.client_tool
    string    Client connection tool
  sql.db_port
    integer    Database port
  sql.db_instance
    string    Database instance
  sql.db_ip
    string    Database IP address.
  sql.db_mac
    string    Database MAC address
  sql.db_port_str
    string    Database port character
  sql.db_service_name
    string    Database service name
  sql.db_session_id
    string    Database connection ID.
  sql.db_type
    string    Database type.
    - MYSQL: MySQL
    - ORACLE: Oracle
    - POSTGRESQL: PostgreSQL
    - SQLSERVER: SQL Server
    - DAMENG
    - TAURUS: TaurusDB
    - DWS
    - KINGBASE: Kingbase
    - GAUSSDBOPENGAUSS: GaussDB/openGauss
    - GREENPLUM: Greenplum
    - HIGHGO: HIGHGO
    - SHENTONG: ShenTong
    - GBASE8A: GBase 8a
    - GBASE8S: GBase 8s
    - GBASEXDM: GBase XDM
    - MONGODB: MongoDB
    - DDS: DDS(MongoDB)
  sql.db_user
    string    Database user.
  sql.end_time
    string    Request end time.
  sql.execute_time
    integer    Execution duration
  sql.field
    string    Operation object type information.
  sql.id
    string    Record ID.
  sql.level
    string    Risk severity.
    - **LOW**: low
    - **MEDIUM**: medium
    - **HIGH**: high
    - **NO_RISK**: none
  sql.lines
    string    Number of rows affected.
  sql.log_result
    string    Login and logout result
  sql.object
    string    Operation object
  sql.object_type
    string    Operation object type
  sql.query_id
    string    Query ID
  sql.query_type
    string    Operation type
  sql.response_length
    integer    Data length.
  sql.response_status
    string    Response status
  sql.rule_id
    string    Rule ID
  sql.rule_name
    string    Rule name.
  sql.rule_type
    string    Rule type
  sql.schema
    string    Database schema
  sql.scope_id
    string    Audit scope ID
  sql.scope_name
    string    Audit scope name
  sql.sql_response
    string    SQL response
  sql.sql_result
    string    SQL processing result
  sql.sql_statement
    string    SQL statement content
  sql.start_time
    string    Request start time
  sql.tcp_session_id
    string    TCP connection ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql": {
    "audit_result": "SUCCESS",
    "client_ip": "100.79.0.247",
    "client_mac": "",
    "client_name": "",
    "client_os_name": "",
    "client_os_user": "",
    "client_port": 0,
    "client_port_str": "--",
    "client_tool": "",
    "db_instance": "",
    "db_ip": "10.0.0.37",
    "db_mac": "",
    "db_port": 3306,
    "db_port_str": "3306",
    "db_service_name": "",
    "db_session_id": "10374",
    "db_type": "MySQL5.7.44-241205",
    "db_user": "root",
    "end_time": "2025-08-07 06:57:43",
    "execute_time": 0,
    "field": null,
    "id": "J8Zcg5gBPj4d6CRtK3Y4",
    "level": "",
    "lines": "1",
    "log_result": "",
    "object": null,
    "object_type": "VARIABLE",
    "query_id": "16d3aeff-c11c-4d22-8e60-d943b9f55dc5",
    "query_type": "SELECT",
    "response_length": 0,
    "response_status": "EXECUT_SUCCESS",
    "rule_id": "",
    "rule_name": "",
    "rule_type": "",
    "schema": "",
    "scope_id": "tcg7LJgBTpKZyZbbeDjk",
    "scope_name": "FULL_AUDIT_RULES",
    "sql_response": null,
    "sql_result": "SUCCESS",
    "sql_statement": "SELECT @@session.transaction_isolation",
    "start_time": "2025-08-07 06:57:43",
    "tcp_session_id": "10374"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
