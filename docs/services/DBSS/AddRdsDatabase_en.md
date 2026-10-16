# AddRdsDatabase

Adding an RDS Database

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/{{instance_id}}/audit/databases/rds`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --databases.[N].id
    required    string    body    RDS database ID, which can be obtained from the ID field of the API for querying the RDS database list.
  --databases.[N].type
    required    string    body    Database type.
    - MYSQL: MySQL
    - ORACLE: Oracle
    - POSTGRESQL: PostgreSQL
    - SQLSERVER: SQL Server
    - DAMENG
    - TAURUS: TaurusDB
    - DWS
    - KINGBASE: Kingbase
    - MARIADB: MariaDB
    - GAUSSDBOPENGAUSS: GaussDB/openGauss
```

## Examples

```bash
hcloud DBSS AddRdsDatabase --cli-profile=profileName --project_id=value --instance_id=value --databases.[N].id=value --databases.[N].type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ret_list.[N].id
    string    RDS database ID
  ret_list.[N].ret_status
    string    Status
    - **SUCCESS**
    - **FAILED**
  ret_list.[N].ret_message
    string    Description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ret_list": [
    {
      "id": "123751d3ee2f47aea64822e98318c6a8in01",
      "ret_message": null,
      "ret_status": "SUCCESS"
    },
    {
      "id": "2343f7285d684fed8b09fac201c3fc7ain01",
      "ret_message": "Unknown error.",
      "ret_status": "FAILED"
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
