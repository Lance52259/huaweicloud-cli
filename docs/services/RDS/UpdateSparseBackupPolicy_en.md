# UpdateSparseBackupPolicy

Modify the sparse backup policies of an instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/sparse-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance ID
  --policies.[N].id
    optional    string    body    Definition
    
    Backup policy ID.
    
    Constraints
    
    A backup policy may be associated with multiple generated backups. Modifying or deleting a policy will take effect for the generated backups associated with this policy. If you shorten the retention period of a policy or delete the policy, the existing full backups associated with this policy can be deleted due to expiration. Check the policy settings carefully.
    
    Range
    
    If no ID is specified, a new backup policy will be added.
    If you enter the ID of an existing backup policy, the backup policy will be modified or deleted. To obtain the ID of a policy, see Querying Sparse Backup Policies.
    To delete a backup policy, set keep_days to 0 and period to null. In addition, you must specify reserve_backups to indicate whether to retain the automated backups that have been created under this backup policy.
    To modify a backup policy, you must specify at least either of period and keep_days.
    
    Default Value
    
    N/A
  --policies.[N].keep_days
    optional    integer    body    Definition
    
    Backup retention days.
    
    Constraints
    
    This parameter is mandatory when you add a policy.
    
    Range
    
    0–3660. The value 0 indicates that the backup policy will be deleted.
    
    Default Value
    
    N/A
  --policies.[N].period
    optional    string    body    Definition
    
    Backup cycle.
    
    Constraints
    
    This field is a cron expression in the UTC time zone. It works together with start_time. The value of start_time for a sparse backup policy is the same as that for the basic backup policy. To obtain the value of start_time for the basic backup policy of an instance, see Obtaining an Automated Backup Policy.
    For example, if the local time zone is UTC+08:00 and the value of start_time queried by an API is 21:00-22:00, the corresponding backup time is 05:00-06:00 local time. If you set the period of a sparse backup policy to 1 * *, the policy will trigger a backup task from 21:00 to 22:00 (UTC) on the 1st day of each month. This corresponds to 05:00 to 06:00 on the 2nd day of each month in your local time zone (UTC+08:00).
    This parameter is mandatory when you add a policy.
    
    Range
    
    The value must be a cron expression in the format of "day month week" in the UTC time zone, and the expression must comply with the following rules for weekly, monthly, or yearly policies:
    · Weekly policy
    The day and month must be set to *. The week can be set to a number ranging from 1 to 7 (1 indicates Monday, 2 indicates Tuesday, and so on). You can enter multiple numbers separated by commas (,).
    Example values:
    \* \* 6 indicates that the task is executed every Saturday.
    \* \* 1,2,3 indicates that the task is executed every Monday, Tuesday, and Wednesday.
    · Monthly policy
    The month and week must be set to *. The day can be set to a number ranging from 1 to 28 or the special character L (indicating the last day of the month). You can enter multiple numbers separated by commas (,).
    Example values:
    1,2 * * indicates that the task is executed on the 1st and 2nd days of each month.
    L * * indicates that the task is executed on the last day of each month.
    · Yearly policy
    The week must be set to *. The day can be set to a number ranging from 1 to 31, and the month can be set to a number ranging from 1 to 12. The combination of the day and month must be a valid date.
    Example values:
    15 3 * indicates that the task is executed on March 15 every year.
    
    Default Value
    
    N/A
  --policies.[N].reserve_backups
    optional    boolean    body    Definition
    
    Whether to retain the backups when deleting a backup policy.
    
    Constraints
    
    This parameter is valid only when keep_days is set to 0. This parameter is mandatory when you delete a backup policy.
    A backup policy may be associated with multiple generated backups. If this parameter is set to false, all backup data associated with the policy will be deleted immediately. Exercise caution when performing this operation.
    
    Range
    
    true: The automated backups associated with the backup policy are retained.
    false: The automated backups associated with the backup policy are deleted immediately when the backup policy is deleted.
    
    Default Value
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpdateSparseBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateSparseBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policies": [
      {
        "id": "58224169-73f0-466f-99e9-5760ed7ace7e",
        "keep_days": 7,
        "period": "* * 1,2,3,4,5,6,7",
        "reserve_backups": true
      }
    ]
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
hcloud RDS UpdateSparseBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
