# UpdateTaurusDbAdvancedBackupPolicy

This API is used to modify same-region backup policies. You can customize basic backup policies and sparse backup policies.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/advanced-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --begin_time
    required    string    body    **Definition**
    
    Start time of the backup time window.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value must be a valid time in the hh:mm format. **hh** ranges from 0 to 23, and **mm** ranges from 0 to 59. The current time is the UTC time.
    
    **Default Value**
    
    N/A
  --end_time
    required    string    body    **Definition**
    
    End time of the backup time window.
    
    **Constraints**
    
    The value of **end_time** must be later than that of **begin_time**.
    
    **Range**
    
    The value must be a valid time in the hh:mm format. **hh** ranges from 0 to 23, and **mm** ranges from 0 to 59. The current time is the UTC time.
    
    **Default Value**
    
    N/A
  --policies.[N].period
    required    string    body    **Definition**
    
    Backup cycle.
    
    **Constraints**
    
    The value must be a cron expression in the format of *day* *month* *week* in the UTC time zone.
    
    **Range**
    
    The *day* can be a number ranging from 1 to 31, the special character * (indicating any value), or the special character L (indicating the last day). You can enter multiple values ranging from 1 to 31 or L and separate them with commas (,).
    The *month* can be a number ranging from 1 to 12 or the special character * (indicating any value).
    The *week* can be a number ranging from 1 to 7 (1 indicates Monday, 2 indicates Tuesday, and so on) or the special character * (indicating any value). You can enter multiple values ranging from 1 to 7 and separate them with commas (,).
    
    Example values:
    - **\* \* 6** indicates that the task is executed every Saturday. This is applicable to weekly policies.
    - **\* \* 1,2,3** indicates that the task is executed every Monday, Tuesday, and Wednesday. This is applicable to weekly policies.
    - **1,2 * *** indicates that the task is executed on the first and second days of each month. This is applicable to monthly policies.
    - **L * *** indicates that the task is executed on the last day of each month. This is applicable to monthly policies.
    - **15 3 *** indicates that the task is executed on March 15 of each year. This is applicable to yearly policies.
    
    **Default Value**
    
    N/A
  --policies.[N].policy_type
    required    string    body    **Definition**
    
    Backup policy type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
      - **base**: basic policy
    
      - **sparse**: sparse policy
    
    **Default Value**
    
    N/A
  --policies.[N].retention_days
    required    integer    body    **Definition**
    
    Number of days for storing backup files.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1 to 732 days
    You can also contact customer service to extend the retention period to up to 3,660 days.
    
    **Default Value**
    
    N/A
  --retention_num_backup_level1
    optional    integer    body    **Definition**
    
    Number of retained level-1 backups.
    
    **Constraints**
    
    This parameter is required when level-1 backup is enabled. Otherwise, this parameter cannot be transferred.
    
    **Range**
    
    - **0**: No level-1 backup is retained.
    - **1**: number of retained level-1 backups
    
    **Default Value**
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": "17:00",
    "end_time": "18:00",
    "policies": [
      {
        "period": "* * 1,2,3,4,5,6,7",
        "policy_type": "base",
        "retention_days": 7
      }
    ],
    "retention_num_backup_level1": 0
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
hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    
    Status.
    
    **Range**
    
    **COMPLETED**: The backup policy is successfully configured.
  instance_id
    string    **Definition**
    Instance ID, which is compliant with the UUID format.
    **Range**
    The value is the same as the instance ID in the request.
  instance_name
    string    **Definition**
    Instance name.
    **Range**
    Instance name corresponding to the instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "21b6ea5a78244de98c1c2622e1dc593ain07",
  "instance_name": "Taurus-123",
  "status": "COMPLETED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
