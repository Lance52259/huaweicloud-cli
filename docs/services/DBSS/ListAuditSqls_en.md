# ListAuditSqls

This API is used to query audit SQL statements.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/audit/sqls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --page
    required    integer    body    Page number
  --size
    required    integer    body    Number of records.
  --time_order
    required    string    body    Time sequence. The value can be:
    - **DESC**: descending order
    - **ASC**: ascending order
  --client_ip
    optional    string    body    Client IP address
  --client_name
    optional    string    body    Client name
  --db_ip
    optional    string    body    Database IP address
  --db_user
    optional    string    body    Database User
  --query_type
    optional    string    body    Query type.
    - LOGIN
    - CREATE_TABLE
    - CREATE_TABLESPACE
    - DROP_TABLE
    - DROP_TABLESPACE
    - DELETE
    - INSERT
    - INSERT_SELECT
    - SELECT
    - SELECT_FOR_UPDATE
    - UPDATE
    - CREATE_USER
    - DROP_USER
    - GRANT
    - OPERATE
    - ALL: ALL
  --risk_levels
    optional    string    body    Risk level
    - HIGH: high
    - MEDIUM: medium
    - LOW: low
    - NO_RISK: none
  --rule_name
    optional    string    body    Rule Name
  --sql_response
    optional    string    body    Response result.
    - **SUCCESS**
    - **FAILED**
  --sql_statement
    optional    string    body    SQL statement
  --time.end_time
    optional    string    body    End time, which must be in pairs with start_time. The format must be yyyy-MM-dd HH:mm:ss. Time when an action occurred, in UTC time.
  --time.start_time
    optional    string    body    Start time, which must be in pairs with end_time. The format must be yyyy-MM-dd HH:mm:ss. Time when an action occurred, in UTC time.
  --time.time_range
    optional    string    body    Time range. This parameter cannot be used together with start_time and end_time. If they are used together, this parameter has a higher priority. The value can be:
    - HALF_HOUR: half an hour
    - HOUR: 1 hour
    - THREE_HOUR: 3 hours
    - TWELVE_HOUR: 12 hours
    - DAY: 1 day
    - WEEK: one week
    - MONTH: one month
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditSqls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditSqls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_ip": "value",
    "client_name": "value",
    "db_ip": "value",
    "db_user": "value",
    "page": 1,
    "query_type": "value",
    "risk_levels": "value",
    "rule_name": "value",
    "size": 1,
    "sql_response": "value",
    "sql_statement": "value",
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    },
    "time_order": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of license files
  count
    integer    Total number of license files
  sqls.[N].sql.id
    string    ID
  sqls.[N].sql.sql_statement
    string    SQL statement
  sqls.[N].sql.client_ip
    string    Client IP address
  sqls.[N].sql.client_name
    string    Client name
  sqls.[N].sql.db_ip
    string    Database IP address
  sqls.[N].sql.db_user
    string    Database Username
  sqls.[N].sql.query_type
    string    Query type.
    - LOGIN: LOGIN
    - CREATE_TABLE
    - CREATE_TABLESPACE
    - DROP_TABLE
    - DROP_TABLESPACE
    - DELETE
    - INSERT
    - INSERT_SELECT
    - SELECT
    - SELECT_FOR_UPDATE
    - UPDATE
    - CREATE_USER
    - DROP_USER
    - GRANT
    - OPERATE
    - ALL
  sqls.[N].sql.operated_obj_info.[N].column_name
    string    Parameter
  sqls.[N].sql.operated_obj_info.[N].object_type
    string    Operation object type.
    - **VARIABLE**: Variables
    - "": empty
  sqls.[N].sql.operated_obj_info.[N].schema_name
    string    Schema name
  sqls.[N].sql.operated_obj_info.[N].sql_type
    string    SQL type.
    - LOGIN: LOGIN
    - CREATE_TABLE
    - CREATE_TABLESPACE
    - DROP_TABLE
    - DROP_TABLESPACE
    - DELETE
    - INSERT
    - INSERT_SELECT
    - SELECT
    - SELECT_FOR_UPDATE
    - UPDATE
    - CREATE_USER
    - DROP_USER
    - GRANT
    - OPERATE
    - ALL
  sqls.[N].sql.operated_obj_info.[N].sys_name
    string    System Name
  sqls.[N].sql.operated_obj_info.[N].table_name
    string    Table Name
  sqls.[N].sql.rule_name
    string    Rule Name
  sqls.[N].sql.risk_level
    string    Risk level. The options are as follows:
    - **HIGH**
    - **MEDIUM**
    - **LOW**
    - NO_RISK
  sqls.[N].sql.start_time
    string    Audit start time
  sqls.[N].sql.sql_response
    string    Response result. The options are as follows:
    - **SUCCESS**
    - **FAILED**
  sqls.[N].sql.db_instance
    string    Database instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "sqls": [
    {
      "sql": {
        "client_ip": "fe80::f816:3eff:feca:22f5",
        "client_name": "",
        "db_instance": "",
        "db_ip": "fe80::f816:3eff:feca:22f5",
        "db_user": "root",
        "id": "o1n8BI8BDdIO3rwS4Rea",
        "operated_obj_info": [
          {
            "column_name": "",
            "object_type": "TABLE",
            "schema_name": "test",
            "sql_type": "CREATE TABLE",
            "sys_name": "",
            "table_name": "test"
          },
          {
            "column_name": "",
            "object_type": "TABLE",
            "schema_name": "test",
            "sql_type": "CREATE",
            "sys_name": "",
            "table_name": "test"
          }
        ],
        "query_type": "CREATE TABLE",
        "risk_level": "",
        "rule_name": "Full audit rules",
        "sql_response": "SUCCESS",
        "sql_statement": "create table test(name varchar(1000), age int)",
        "start_time": "2024-04-22 08:46:02"
      }
    },
    {
      "sql": {
        "client_ip": "fe80::f816:3eff:feca:22f5",
        "client_name": "",
        "db_instance": "",
        "db_ip": "fe80::f816:3eff:feca:22f5",
        "db_user": "root",
        "id": "pFn8BI8BDdIO3rwS4Rea",
        "operated_obj_info": [
          {
            "column_name": "",
            "object_type": "",
            "schema_name": "test",
            "sql_type": "CREATE",
            "sys_name": "",
            "table_name": ""
          }
        ],
        "query_type": "CREATE",
        "risk_level": "",
        "rule_name": "Full audit rules",
        "sql_response": "FAILED",
        "sql_statement": "create table test",
        "start_time": "2024-04-22 08:46:02"
      }
    }
  ],
  "total": 2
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
