# ListAuditDatabases

Querying databases

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/{{instance_id}}/dbss/audit/databases`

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
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    **Constraints**
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    **Default Value**:
    The default value is 100.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    The default value is 0.
  --status
    optional    string    query    Instance Status
    - ON: enabled
    - OFF: disabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditDatabases --skeleton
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
    "limit": "value",
    "offset": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].database.id
    string    The database record ID.
  databases.[N].database.name
    string    Database name
  databases.[N].database.type
    string    Type of the database to be added. The value can be:
    - MYSQL: MySQL
    - ORACLE: Oracle
    - POSTGRESQL: PostgreSQL
    - SQLSERVER: SQL Server
    - DAMENG: Dameng
    - TAURUS: Taurus
    - DWS
    - KINGBASE: Kingbase
    - GAUSSDBOPENGAUSS: GaussDB(for openGauss)
    - GREENPLUM: Greenplum
    - HIGHGO: HighGo
    - SHENTONG: ShenTong
    - GBASE8A: GBase 8a
    - GBASE8S: GBase 8s
    - GBASEXDM: GBase XDM
    - MONGODB: MongoDB
    - DDS: DDS (Document Database Service)
  databases.[N].database.version
    string    DB Version
  databases.[N].database.charset
    string    Database characters set.
    - GBK
    - UTF8
  databases.[N].database.ip
    string    Database IP address
  databases.[N].database.port
    string    Database Port
  databases.[N].database.os
    string    Database OS
  databases.[N].database.status
    string    Instance status.
    - ON: enabled
    - OFF: disabled
  databases.[N].database.instance_name
    string    Database instance
  databases.[N].database.audit_status
    string    Database status. The value can be:
    - **ACTIVE**: running
    - **SHUTOFF**: The instance is shut down.
    - **ERROR**: faulty
  databases.[N].database.agent_url.[N]
    array<string>    Unique ID of an agent
  databases.[N].database.db_classification
    string    Database types. The options are as follows:
    - RDS
    - ECS: self-built database
  databases.[N].database.rds_audit_switch_mismatch
    boolean    The audit switch status of the RDS instance does not match. When the database audit function is enabled and the log upload function on RDS is disabled, the value of this field is true.
  databases.[N].database.rds_id
    string    ID of the RDS database.
  databases.[N].database.rds_obj_info
    string    RDS database information.
  databases.[N].database.dws_obj_info
    string    GaussDB(DWS) database information.
  databases.[N].database.clouddb_obj_info
    string    Cloud database information. This field has been discarded.
  total
    integer    Total number of license files
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "database": {
        "agent_url": [
          "zrKw83gBCwCqSg3Bkt1P"
        ],
        "audit_status": null,
        "charset": "UTF8",
        "db_classification": "ECS",
        "id": "zLKv83gBCwCqSg3BJt0m",
        "instance_name": "",
        "ip": "192.168.0.204",
        "name": "db01",
        "os": "LINUX64",
        "port": "3306",
        "status": "OFF",
        "type": "MYSQL",
        "version": "5.0"
      }
    }
  ]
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
