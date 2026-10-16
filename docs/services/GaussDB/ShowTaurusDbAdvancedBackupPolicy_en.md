# ShowTaurusDbAdvancedBackupPolicy

This API is used to query automated backup policies of an instance, including the basic backup policy and sparse backup policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/advanced-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud GaussDB ShowTaurusDbAdvancedBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  begin_time
    string    **Definition**
    
    Start time of the backup time window.
    
    **Range**
    
    The value cannot be left blank. It must be a valid value in the hh:mm format. The current time is the UTC time.
  end_time
    string    **Definition**
    
    End time of the backup time window.
    
    **Range**
    
    The value cannot be left blank. It must be a valid value in the hh:mm format. The current time is the UTC time. The value of **end_time** must be later than that of **begin_time**.
  retention_num_backup_level1
    integer    **Definition**
    
    Number of retained level-1 backups. This parameter is returned when level-1 backup is enabled.
    
    **Range**
    
    N/A
  policies.[N].retention_days
    integer    **Definition**
    
    Backup retention days.
    
    **Range**
    
    1–732
    You can also contact customer service to extend the retention period to up to 3,660 days.
  policies.[N].period
    string    **Definition**
    
    Backup cycle.
    
    **Range**
    
    The value must be a cron expression in the format of *day* *month* *week* in the UTC time zone.
    The *day* can be a number ranging from 1 to 31, the special character * (indicating any value), or the special character L (indicating the last day). You can enter multiple values ranging from 1 to 31 or L and separate them with commas (,).
    The *month* can be a number ranging from 1 to 12 or the special character * (indicating any value).
    The *week* can be a number ranging from 1 to 7. You can enter multiple numbers separated by commas (,).
  policies.[N].policy_type
    string    **Definition**
    
    Type of an automated backup policy.
    
    **Range**
      - **base**: basic policy
      - **sparse**: sparse policy
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "19:00",
  "end_time": "20:00",
  "policies": [
    {
      "period": "* * 1,2,3,4,5",
      "policy_type": "base",
      "retention_days": 7
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
