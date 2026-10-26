# ShowBatchTask

This API is used by an application to query a specific batch task on the platform, including the task content, task status, task completion statistics, and subtask list.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/batchtasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --task_id
    required    string    path    **Parameter description**: batch task ID. It is allocated by the platform during batch task creation.
    **Value**: The value can contain a maximum of 24 characters. Only lowercase letters a to f and digits are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --target
    optional    string    query    **Parameter description**: Indicates the target of a batch operation. When **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **deleteDevices**, **freezeDevices**, **unfreezeDevices**, **createCommands**, **createAsyncCommands**, **createMessages**, or **updateDeviceShadows**, set this parameter to **device_id**.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --task_detail_status
    optional    string    query    **Parameter description**: Indicates the execution status of a subtask. This parameter is optional.
    **Value**:
    - **Success**: The task is executed.
    - **Fail**: The task execution failed.
    - **Processing**: The task is being executed.
    - **FailWaitRetry**: The task is waiting for retry after execution failure.
    - **Stopped**: The task is stopped.
    - **Waitting**: The task is waiting to be executed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ShowBatchTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ShowBatchTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "target": "value",
    "task_detail_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ShowBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  batchtask.task_id
    string    Batch task ID. It is allocated by the platform during batch task creation.
  batchtask.task_name
    string    Batch task name.
  batchtask.task_type
    string    Batch task type. Options:
    - **softwareUpgrade**: software upgrade task
    - **firmwareUpgrade**: firmware upgrade task
    - **createDevices**: batch device creation task
    - **deleteDevices**: batch device deletion task
    - **freezeDevices**: batch device freezing task
    - **unfreezeDevices**: batch device unfreezing task
    - **createCommands**: task for creating synchronous commands in batches
    - **createAsyncCommands**: task for creating asynchronous commands in batches
    - **createMessages**: batch message creation task
    - **updateDeviceShadows**: task for configuring device shadows in batch
    - **updateDevices**: batch device update task
  batchtask.task_mode
    string    **Parameter description**: batch task mode. Currently, only the gateway mode is supported. This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, if the device to be upgraded is a child device of a gateway, the version information obtaining notification and upgrade notification delivered by the IoT platform carry **task_id** (ID of the software/firmware upgrade batch task) and **sub_device_count** (number of child devices to be upgraded in a batch task).
    **Value**: **GATEWAY** (gateway mode).
  batchtask.task_ext_info
    object    **Parameter description**: extended information of batch tasks This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, this parameter is carried in the version information obtaining notification and upgrade notification delivered by the IoT platform.
    **Value**: a maximum of 512 characters.
  batchtask.targets.[N]
    array<string>    Batch task targets. When **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **deleteDevices**, **freezeDevices**, **unfreezeDevices**, **createCommands**, **createAsyncCommands**, **createMessages**, or **updateDeviceShadows**, set this parameter to a device ID list.
  batchtask.targets_filter.{*}
    object    Parameters for filtering task targets. The value is in JSON format (key-value pairs). Supported filter key is **group_ids** and its value is a list of group IDs, for example, **["e495cf17-ff79-4294-8f64-4d367919d665"]**. Devices matching the filter will become the task targets.
  batchtask.document
    object    Task execution data file in JSON format. When **task_type** is set to **softwareUpgrade** or **firmwareUpgrade**, the JSON file contains the key-value pair. Set **key** to **package_id** and **value** to IDs of the software or firmware packages uploaded on the platform. IDs can be obtained from the software library on the platform. When **task_type** is set to **createCommands**, the JSON file contains command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}**. For details, see [Synchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0038.html). When **task_type** is set to **createAsyncCommands**, the JSON file contains command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}**. For details, see [Asynchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0040.html). When **task_type** is set to **updateDeviceShadows**, the JSON file contains command parameters, for example, **{"shadow": [{"service_id": "WaterMeter","desired": {"temperature": "60"}}]}**. For details, see [Configuring Desired Properties in a Device Shadow](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0072.html).
  batchtask.task_policy.schedule_time
    string    **Parameter description**: time when the task is executed.
    **Value**: The task is executed within 7 days. If this parameter is not specified, the task is executed immediately. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  batchtask.task_policy.retry_count
    integer    **Parameter description**: number of automatic retries upon failure for subtasks.
    **Value**: This parameter is mandatory if **retry_interval** is specified. Up to five retries are supported.
  batchtask.task_policy.retry_interval
    integer    **Parameter description**: interval for automatic retries upon failure for subtasks, in minutes.
    **Value**: The maximum value is **1440** (24 hours). If this parameter is not passed, subtasks will not be retried. This parameter is mandatory if **retry_count** is specified.
  batchtask.status
    string    (Optional) Batch task status. Options:
    - **Initializing**: The batch task is being initialized.
    - **Waitting**: The batch task is waiting to be executed.
    - **Processing**: The task is being executed.
    - **Success**: The task is executed.
    - **Fail**: The task fails to be executed.
    - **PartialSuccess**: Only some subtasks in the batch task are executed.
    - **Stopped**: The batch task is stopped.
  batchtask.status_desc
    string    Description of the batch task status (including the error information of the parent task).
  batchtask.task_progress.total
    integer    Total number of subtasks.
  batchtask.task_progress.processing
    integer    Number of subtasks that are being executed.
  batchtask.task_progress.success
    integer    Number of subtasks that are executed.
  batchtask.task_progress.fail
    integer    Number of subtasks that fail.
  batchtask.task_progress.waitting
    integer    Number of subtasks to execute.
  batchtask.task_progress.fail_wait_retry
    integer    Number of subtasks waiting for retry.
  batchtask.task_progress.stopped
    integer    Number of stopped subtasks.
  batchtask.task_progress.removed
    integer    Indicates the number of removed subtasks.
  batchtask.task_progress.device_in_progress
    integer    Indicates the number of processing subtasks for custom device tasks.
  batchtask.task_progress.rejected
    integer    Indicates the number of rejected subtasks for custom device tasks.
  batchtask.create_time
    string    Time when the batch task was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  task_details.[N].target
    string    Batch task targets.
  task_details.[N].status
    string    Execution status of the subtask. Options:
    - **Waitting**: The task is waiting to be executed.
    - **Processing**: The task is being executed.
    - **Success**: The task is executed.
    - **Fail**: The task fails to be executed.
    - **FailWaitRetry**: The task is waiting to be retried after execution failure.
    - **Stopped**: The task is stopped.
  task_details.[N].output
    string    Output information about subtask execution.
  task_details.[N].error.error_code
    string    Error Code
  task_details.[N].error.error_msg
    string    Error description.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batchtask": {
    "create_time": "20151212T121212Z",
    "document": {
      "package_id": "32822e5744a45ede319d2c50"
    },
    "status": "Success",
    "status_desc": "string",
    "targets": [
      "e495cf17-ff79-4294-8f64-4d367919d665"
    ],
    "targets_filter": {
      "group_ids": [
        "e495cf17-ff79-4294-8f64-4d367919d665"
      ]
    },
    "task_id": "5c8ba99030344005c02316ad",
    "task_name": "testname",
    "task_policy": {
      "retry_count": 5,
      "retry_interval": 60,
      "schedule_time": "20151212T121212Z"
    },
    "task_progress": {
      "fail": 0,
      "fail_wait_retry": 0,
      "processing": 0,
      "stopped": 0,
      "success": 0,
      "total": 0,
      "waitting": 0
    },
    "task_type": "softwareUpgrade"
  },
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  },
  "task_details": [
    {
      "error": {
        "error_code": "IOTDA.000002",
        "error_msg": "The request is unauthorized."
      },
      "output": "success",
      "status": "Success",
      "target": "e495cf17-ff79-4294-8f64-4d367919d665"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
