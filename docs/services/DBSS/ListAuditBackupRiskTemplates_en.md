# ListAuditBackupRiskTemplates

Obtain the risk export configuration list.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/{{instance_id}}/backup/risk/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DBSS ListAuditBackupRiskTemplates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].db_id
    string    The database record ID.
  templates.[N].db_ip
    string    Database IP address
  templates.[N].db_name
    string    Database name
  templates.[N].db_port
    integer    Database Port
  templates.[N].id
    string    Configuration ID
  templates.[N].status
    integer    Status. The options are as follows:
    - **0**: disabled
    - **1**: enabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "db_id": "twS8v5gBhN3UjKKcoyJ6",
      "db_ip": "10.0.2.3",
      "db_name": "pgtest",
      "db_port": 5300,
      "id": null,
      "status": 0
    },
    {
      "db_id": "UAQ2xZgBhN3UjKKchSay",
      "db_ip": "192.168.1.62",
      "db_name": "rds-chen2025",
      "db_port": 5432,
      "id": null,
      "status": 0
    },
    {
      "db_id": "4YF4Y5gBzqyXNYgsjgsC",
      "db_ip": "122.24.4.52",
      "db_name": "testmu",
      "db_port": 1,
      "id": null,
      "status": 0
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
