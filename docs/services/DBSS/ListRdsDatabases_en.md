# ListRdsDatabases

Querying the RDS Database List

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/databases/rds`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --db_type
    required    string    query    **Definition**
    Database type.
    **Constraints**
    The value is case-sensitive and can contain only characters in the value range.
    **Range**
      - MYSQL: Mysql
      - ORACLE: Oracle
      - POSTGRESQL: PostgreSQL
      - SQLSERVER: SQL Server
      - DAMENG: DAMENG
      - TAURUS: TaurusDB
      - DWS: GaussDB DWS
      - KINGBASE: KINGBASE
      - MARIADB: MariaDB
      - GAUSSDBOPENGAUSS: GaussDB/openGauss
    **Default value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    ** Restrictions**:
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 100
    ** Default value**:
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
```

## Examples

```bash
hcloud DBSS ListRdsDatabases --cli-profile=profileName --project_id=value --db_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].id
    string    ID
  databases.[N].db_name
    string    Database name
  databases.[N].status
    string    Instance status.
    - BUILD: The instance is being created.
    - ACTIVE: The instance is normal.
    - FAILED: The instance is abnormal.
    - FROZEN: The instance is frozen.
    - MODIFYING: The instance is being scaled out.
    - REBOOTING: The instance is being restarted.
    - RESTORING: The instance is being restored.
    - MODIFYING INSTANCE TYPE: The instance is changing to primary/standby.
    - SWITCHOVER: A primary/standby switchover is being performed.
    - MIGRATING: The instance is being migrated.
    - BACKING UP: The instance is being backed up.
    - MODIFYING DATABASE PORT: The database port is being changed for the instance.
    - STORAGE FULL: The instance disk space is full.
  databases.[N].port
    string    Database Port
  databases.[N].ip
    string    Database IP address
  databases.[N].instance_name
    string    RDS instance name
  databases.[N].type
    string    Database type.
    - MYSQL: MySql
    - ORACLE: Oracle
    - POSTGRESQL: PostgreSQL
    - SQLSERVER: SQL Server
    - DAMENG
    - TAURUS: TaurusDB
    - DWS
    - KINGBASE: KINGBASE
    - MARIADB: MariaDB
    - GAUSSDBOPENGAUSS: GaussDB/openGauss
  databases.[N].version
    string    Version
  databases.[N].is_supported
    boolean    Whether agent-free audit is supported
  databases.[N].enterprise_id
    string    Enterprise project ID
  total_count
    integer    Total number of license files
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "db_name": "rds-cwx1216198",
      "enterprise_id": "0",
      "id": "5a5c4ca8b10f4b00bc88e03866fe3fd4in01",
      "instance_name": "rds-cwx1216198",
      "ip": "192.168.0.159",
      "is_supported": null,
      "port": "3306",
      "status": "ACTIVE",
      "type": "MySQL",
      "version": "5.7"
    },
    {
      "db_name": "rds-5c25",
      "enterprise_id": "0",
      "id": "3f1cfaac552e42f1bb9855993586076cin01",
      "instance_name": "rds-5c25",
      "ip": "192.168.0.14",
      "is_supported": null,
      "port": "3306",
      "status": "FROZEN",
      "type": "MySQL",
      "version": "5.7"
    }
  ],
  "total_count": 2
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
