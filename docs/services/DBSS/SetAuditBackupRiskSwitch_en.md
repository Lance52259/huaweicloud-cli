# SetAuditBackupRiskSwitch

Risk export switch (by domain ID).

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{domain_id}}/audit/{{instance_id}}/backup/risk/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    **Definition**
    Account ID. Obtain the value by calling the IAM API for querying IAM user details.
    **Constraints**
    N/A
    **Range**
    Determined by the value of the IAM API used for [querying user tokens].
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
  --db_id
    required    string    body    The database record ID.
  --status
    required    integer    body    Backup
    - 0: disabled
    - 1: enabled
  --cycle
    optional    string    body    Backup period.
    - PER_DAY: every day
    - PER_WEEK: every week
    - PER_MONTH: every month
    - PER_HOUR: every hour
    - FIVE_MIN: every 5 minutes
```

## Examples

1. Run `hcloud DBSS SetAuditBackupRiskSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS SetAuditBackupRiskSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cycle": "value",
    "db_id": "value",
    "status": 1
  },
  "path": {
    "domain_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud DBSS SetAuditBackupRiskSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result.
    - **SUCCESS**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "SUCCESS"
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
