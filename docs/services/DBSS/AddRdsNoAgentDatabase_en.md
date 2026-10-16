# AddRdsNoAgentDatabase

Add an RDS database. V1 is no longer maintained and will be brought offline.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/dbss/audit/databases/rds`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --databases.[N].db_name
    required    string    body    Database name
  --databases.[N].enterprise_id
    required    string    body    Enterprise project ID
  --databases.[N].id
    required    string    body    The database record ID.
  --databases.[N].instance_name
    required    string    body    Database instance name
  --databases.[N].ip
    required    string    body    Database IP address
  --databases.[N].port
    required    string    body    Database Port
  --databases.[N].status
    required    string    body    Database status.
    - ON: enabled
    - OFF: disabled
  --databases.[N].type
    required    string    body    Database type.
    - MYSQL: MySQL
    - ORACLE: Oracle
    - POSTGRESQL: PostgreSQL
    - TAURUS: TaurusDB
    - DWS
    - GAUSSDBOPENGAUSS: GaussDB/openGauss
    - DDS: DDS(MongoDB)
  --databases.[N].version
    required    string    body    DB Version
  --databases.[N].enterprise_name
    optional    string    body    Specifies the enterprise project name.
  --total_count
    optional    integer    body    Total number of license files
```

## Examples

1. Run `hcloud DBSS AddRdsNoAgentDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS AddRdsNoAgentDatabase --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "databases": [
      {
        "db_name": "value",
        "enterprise_id": "value",
        "enterprise_name": "value",
        "id": "value",
        "instance_name": "value",
        "ip": "value",
        "port": "value",
        "status": "value",
        "type": "value",
        "version": "value"
      }
    ],
    "total_count": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS AddRdsNoAgentDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  illegal_db_id.[N]
    array<string>    ID of the database instance that fails to be added
  legal_db_id.[N]
    array<string>    ID of the database instance that is successfully added
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "illegal_db_id": [],
  "legal_db_id": [
    "123751d3ee2f47aea64822e98318c6a8in01",
    "2343f7285d684fed8b09fac201c3fc7ain01"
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
