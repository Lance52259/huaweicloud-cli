# ShowKernelUpgradeCheckResult

This API is used to query the instance upgrade pre-check result.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/database-version/upgrade/pre-check-result`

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
  --databases_instance_infos.[N].current_version
    required    string    body    **Definition**
    
    Current kernel version of the instance. You can obtain it by calling the API [Querying the Kernel Version](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowInstanceDatabaseVersion.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --databases_instance_infos.[N].instance_id
    required    string    body    **Definition**
    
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
hcloud GaussDB ShowKernelUpgradeCheckResult --cli-profile=profileName --project_id=value --databases_instance_infos.[N].current_version=value --databases_instance_infos.[N].instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  upgrade_precheck_result
    string    **Definition**：
    
    Pre-check Result.
    
    **Range**：
    
    - true：Success.
    - false：Failure.
  updated_at
    integer    **Definition**：
    
    Completion time of the pre-check.
    
    **Range**：
    
    The format is a UNIX timestamp, with the unit being milliseconds and the time zone being UTC standard time zone.
  upgrade_precheck_detail.[N].check_item
    string    **Definition**：
    
    Upgrade the pre-upgrade check items.
    
    **Range**：
    
    - Upgrade permission check：Upgrade permission check.
    - Instance version check：Instance source version check.
    - Resource check：Resource check.
    - Upgrade feature compatibility check：Upgrade feature compatibility check.
  upgrade_precheck_detail.[N].check_description
    string    **Definition**：
    
    Description of the pre-upgrade check items.
    
    **Range**：
    
    Not involved.
  upgrade_precheck_detail.[N].check_object
    string    **Definition**：
    
    Upgrade the pre-check object.
    
    **Range**：
    
    Not involved.
  upgrade_precheck_detail.[N].check_status
    string    **Definition**：
    
    Upgrade the check status of the pre-check items.
    
    **Range**：
    
    - passed：Inspection passed.
    - failed：Check failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "updated_at": 1775802349268,
  "upgrade_precheck_detail": [
    {
      "check_description": "The operation not supported. Contact the administrator please.",
      "check_item": "Upgrade permission check",
      "check_object": "user permission",
      "check_status": "failed"
    }
  ],
  "upgrade_precheck_result": "false"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
