# ModifyBackupVaultLock

This API is used to enable or extend the backup compliance lock for an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/vault-lock`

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
    
    - en-us
    - zh-cn
    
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
  --action
    required    string    body    **Definition**
    
    Operation.
    
    **Constraints**
    
    Currently, only enabling and extending the backup compliance lock are supported. The value is case-insensitive.
    
    **Range**
    - **enable**: enabling the backup compliance lock
    - **extend**: extending the backup compliance lock
    
    **Default Value**
    
    enable
  --backup_vaultlock_info.lock_policy
    required    boolean    body    **Definition**
    
    Compliance lock policy.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    Currently, this parameter can only be set to **true**, indicating that the compliance lock is enabled or extended.
    
    **Default Value**
    
    true
  --backup_vaultlock_info.lock_retention_days
    required    integer    body    **Definition**
    
    Retention period of the compliance lock, in days.
    
    **Constraints**
    
    The retention period can only be configured in days.
    
    **Range**
    
    1–36500
    
    **Default Value**
    
    1
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ModifyBackupVaultLock --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyBackupVaultLock --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "enable",
    "backup_vaultlock_info": {
      "lock_policy": true,
      "lock_retention_days": 0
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
hcloud GaussDB ModifyBackupVaultLock --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**
    
    Backup compliance lock enabling or extension status.
    
    **Range**
    - success
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
