# SetAuditBackupSwitch

Enable/Disable backup.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{domain_id}}/audit/{{instance_id}}/backup/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --bucket_name
    required    string    body    OBS Bucket Name
  --cycle
    required    string    body    Backup Cycle
    - PER_DAY: every day
    - PER_WEEK: weekly
    - PER_MONTH: monthly
    - PER_HOUR: every hour
    - FIVE_MIN: every 5 minutes
  --mode
    required    string    body    Backup Mode
    - AUTO: automatic backup
  --status
    required    integer    body    Specifies the switch status.
    - 0: disabled
    - 1: enabled
  --trigger_time
    required    string    body    Trigger time, in yyyy-MM-dd HH:mm:ss format.
  --bucket_root_path
    optional    string    body    Backup Root Path
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS SetAuditBackupSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS SetAuditBackupSwitch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "cbh-ynf",
    "bucket_root_path": "/test",
    "cycle": "PER_HOUR",
    "mode": "AUTO",
    "status": 0,
    "trigger_time": "2025-08-05 09:52:41"
  },
  "path": {
    "domain_id": "value",
    "instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS SetAuditBackupSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
