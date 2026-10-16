# ShowInstanceTask

This API is used to query the task details of an IoTDA instance.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  --task_id
    required    string    path    **Parameter description**: instance task ID.
    **Value**: Enter up to 64 characters, including lowercase letters (a to f), digits, and hyphens (-).
```

## Examples

```bash
hcloud IoTDM ShowInstanceTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Parameter description**: instance task ID.
    **Value**: Enter up to 64 characters, including lowercase letters (a to f), digits, and hyphens (-).
  type
    string    **Parameter description**: instance task type.
    **Range**:
    - **CREATE**: instance creation task
    - **MODIFY**: task for changing instance specifications
    - **DELETE**: instance deletion task
    - **FREEZE**: instance freezing task
    - **UNFREEZE**: instance unfreezing task
    - **UPDATE_ACCESS_CONFIG**: task for modifying instance access information
    - **UPDATE_ALLOW_LISTS**: task for modifying the instance access whitelist
    - **OPEN_SNAT**: task for enabling SNAT configuration of an instance
  status
    string    **Parameter description**: task status.
    **Range**:
    - **PENDING**: The task is waiting to be executed.
    - **RUNNING**: The task is being executed.
    - **SUCCESS**: The task is executed successfully.
    - **FAILED**: The task fails to be executed.
  status_detail
    string    **Parameter description**: task status description.
  create_time
    string    **Parameter description**: time when the instance task is created. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  start_time
    string    **Parameter description**: time when the instance task starts. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  end_time
    string    **Parameter description**: time when the instance task ends. Format: yyyy-MM-dd'T'HH:mm:ss.SSS'Z'
  target_config.flavor.type
    string    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  target_config.flavor.size
    integer    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  target_config.charge_mode
    string    **Parameter description**: payment mode of the instance.
    **Range**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
  operate_window.start_time
    string    **Parameter description**: start time of the change time window. The value is UTC time in HH:mm format.
  operate_window.end_time
    string    **Parameter description**: end time of the change time window. The value is UTC time in HH:mm format.
  progress
    integer    **Parameter description**: task progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2021-08-19T01:52:49.493Z",
  "end_time": "2021-08-19T01:52:49.492Z",
  "operate_window": {
    "end_time": "22:00",
    "start_time": "18:00"
  },
  "progress": 80,
  "start_time": "2021-08-19T01:52:49.492Z",
  "status": "PENDING",
  "target_config": {
    "flavor": {
      "size": 2,
      "type": "iotda.standard.s2"
    }
  },
  "task_id": "075f413d-a3bb-4243-974d-8eb9221c1234",
  "type": "MODIFY"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
