# CheckScheduleTaskExist

This API is used to check whether an instance has any scheduled tasks of the same type in the task center.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/schedule-tasks/exist`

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
  --schedule_type
    required    string    body    **Definition**
    Type of a scheduled task.
    
    **Constraints**
    N/A
    
    **Range**
    - **PROXY_VERSION_UPGRADE**: upgrading the minor version of a proxy instance
    - **VERSION_UPGRADE**: upgrading the minor version of a DB instance
    - **RESIZE_FLAVOR**: changing instance specifications
    - **REBOOT_NODE**: rebooting a node
    - **REBOOT_INSTANCE**: rebooting a DB instance
    
    **Default Value**
    N/A
  --proxy_id
    optional    string    body    **Definition**
    Proxy instance ID.
    To obtain this value, see [Querying Proxy Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlProxyList.html).
    
    **Constraints**
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDB CheckScheduleTaskExist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckScheduleTaskExist --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "proxy_id": "value",
    "schedule_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CheckScheduleTaskExist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  exist
    boolean    **Definition**
    
    Whether the scheduled task type exists.
    **Range**
    - **true**: The specified scheduled task type already exists.
    - **false**: The specified scheduled task type does not exist.
  scheduled_tasks.[N].create_time
    integer    **Definition**
    
    Task creation time.
    
    **Range**
    N/A
  scheduled_tasks.[N].datastore_type
    string    **Definition**
    
    Database type.
    
    **Range**
    Only **gaussdb-mysql** is supported.
  scheduled_tasks.[N].end_time
    integer    **Definition**
    
    Task end time.
    
    **Range**
    N/A
  scheduled_tasks.[N].instance_id
    string    **Definition**
    
    ID of the instance associated with the task.
    
    **Range**
    N/A
  scheduled_tasks.[N].instance_name
    string    **Definition**
    
    Name of the instance associated with the task.
    
    **Range**
    N/A
  scheduled_tasks.[N].instance_status
    string    **Definition**
    
    Status of the instance associated with the task.
    
    **Range**
    - **NORMAL**: The instance is available.
    - **BACKING_UP**: The instance is being backed up.
    - **MODIFYING**: The instance is being modified.
    - **REBUILDING**: The instance is being rebuilt.
    - **RESTORING**: The instance is being restored.
    - **FROZEN**: The instance is frozen.
    - **FAILED**: The instance is abnormal.
    - **DELETING**: The instance is being deleted.
    - **CREATE_FAILED**: The instance failed to be created.
  scheduled_tasks.[N].project_id
    string    **Definition**
    
    Tenant project ID.
    
    **Range**
    N/A
  scheduled_tasks.[N].proxy_id
    string    **Definition**
    
    ID of the proxy instance used by the task.
    
    **Range**
    N/A
  scheduled_tasks.[N].proxy_name
    string    **Definition**
    
    Name of the proxy instance used by the task.
    
    **Range**
    N/A
  scheduled_tasks.[N].start_time
    integer    **Definition**
    
    Task start time.
    
    **Range**
    N/A
  scheduled_tasks.[N].target_config.{*}
    string    **Definition**
    
    Target configuration information of the task, which is stored in key-value pairs.
    
    **Range**
    N/A
  scheduled_tasks.[N].task_id
    string    **Definition**
    
    Task ID, which uniquely identifies a task.
    
    **Range**
    N/A
  scheduled_tasks.[N].task_name
    string    **Definition**
    
    Task name.
    
    **Range**
    N/A
  scheduled_tasks.[N].task_order
    integer    **Definition**
    
    Task execution order.
    
    **Range**
    N/A
  scheduled_tasks.[N].task_status
    string    **Definition**
    
    Task status.
    
    **Range**
    - **RUNNING**: The task is being executed.
    - **SUCCESS**: The task is successfully executed.
    - **FAIL**: The task failed to be executed.
    - **CANCELED**: The task is canceled.
    - **WAITING**: The task is waiting for execution.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "exist": true,
  "scheduled_tasks": [
    {
      "create_time": 0,
      "datastore_type": "string",
      "end_time": 0,
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "project_id": "string",
      "proxy_id": "string",
      "proxy_name": "string",
      "start_time": 0,
      "target_config": {
        "{*}": "string"
      },
      "task_id": "string",
      "task_name": "string",
      "task_order": 0,
      "task_status": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
