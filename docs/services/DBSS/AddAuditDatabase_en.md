# AddAuditDatabase

This API is used to add a self-built database.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/audit/databases`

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
  --database.charset
    required    string    body    Character set. The options are as follows:
    - GBK
    - UTF8
  --database.db_classification
    required    string    body    Database classification. The value can be:
    - RDS
    - ECS: self-built database
  --database.ip
    required    string    body    Database IP address
  --database.name
    required    string    body    Database name
  --database.os
    required    string    body    Database OS.
    - LINUX64
    - WINDOWS64
    - UNIX
  --database.port
    required    string    body    Database Port
  --database.type
    required    string    body    Database type.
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
  --database.version
    required    string    body    DB Version
  --database.instance_name
    optional    string    body    Database instance name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS AddAuditDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS AddAuditDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": {
      "charset": "UTF8",
      "db_classification": "ECS,ECS",
      "instance_name": "testaaa",
      "ip": "1.1.1.1",
      "name": "test",
      "os": "LINUX64,WINDOWS64,UNIX",
      "port": 66,
      "type": "POSTGRESQL",
      "version": 7.4
    }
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
hcloud DBSS AddAuditDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The database record ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "Fadq-Y4B51p4J06sRc4F"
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
