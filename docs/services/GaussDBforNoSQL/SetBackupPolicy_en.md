# SetBackupPolicy

This API is used to set an automated backup policy.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --backup_policy.keep_days
    required    integer    body    Number of days to retain the generated backup files.
    Value range: 0-35. The value 0 indicates that the automated backup policy is disabled.
  --backup_policy.period
    optional    string    body    Backup cycle configuration. Data will be automatically backed up on the selected days every week.
    Value range: The value is a number separated by DBS case commas (,). The number indicates the week. The restrictions on the backup retention period are as follows:
    - This parameter is not transferred if its value is set to 0.
    - If you set the retention period to 1 to 6 days, data is automatically backed up each day of the week. Set the parameter value to 1,2,3,4,5,6,7.
    - If you set the retention period to 7 to 732 days, select at least one day of the week for the backup cycle. Example value: 1,2,3,4
  --backup_policy.start_time
    optional    string    body    Backup time window. Automated backups will be triggered during the backup time window. This parameter is mandatory if the automated backup policy is enabled. This parameter is not transferred if the automated backup policy is disabled.
    The value must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    - The HH value must be 1 greater than the hh value.
    - The values of mm and MM must be the same and must be set to any of the following: 00, 15, 30, and 45.
    - If this parameter is not transferred, the default backup time window is from 00:00 to 01:00.
    - Example value: 23:00-00:00
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL SetBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SetBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "keep_days": 1,
      "period": "value",
      "start_time": "value"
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
hcloud GaussDBforNoSQL SetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
