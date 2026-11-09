# CreateBatchTask

This API is used by an application to create a batch task to perform batch operations on multiple devices. You can upgrade software and firmware, create, delete, freeze, and unfreeze devices, and create command tasks in batches.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/batchtasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --task_name
    required    string    body    **Parameter description**: batch task name.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and underscores (_) are allowed.
  --task_type
    required    string    body    **Parameter description**: batch task type.
    **Options**:
    - **softwareUpgrade**: software upgrade task
    - **firmwareUpgrade**: firmware upgrade task
    - **moduleUpgrade**: module upgrade task
    - **createDevices**: batch device creation task
    - **deleteDevices**: batch device deletion task
    - **freezeDevices**: batch device freezing task
    - **unfreezeDevices**: batch device unfreezing task
    - **createCommands**: task for creating synchronous commands in batches
    - **createAsyncCommands**: task for creating asynchronous commands in batches
    - **createMessages**: batch message creation task
    - **updateDeviceShadows**: task for configuring device shadows in batch
    - **updateDevices**: batch device update task
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the batch task to create will belong. If this parameter is not specified, the batch task to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --document
    optional    object    body    **Parameter description**: task execution data file, in JSON format (key-value pairs). This parameter is supported when **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **createCommands**, **createAsyncCommands**, **createMessages**, or **updateDeviceShadows**.
    - When **task_type** is set to **firmwareUpgrade** or **softwareUpgrade** or **moduleUpgrade**: Set the key to **package_ids** and its value to IDs of the software or firmware packages uploaded to the platform. IDs can be obtained from the software library on the platform. Example: **{"package_ids": ["32822e5744a45ede319d2c50"]}**.
    - When **task_type** is set to **createCommands**: Enter synchronous command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}**. For details, see [Synchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0038.html).
    - When **task_type** is set to **createAsyncCommands**: Set asynchronous command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}**. For details, see [Asynchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0040.html).
    - When **task_type** is set to **createMessages**: Set message delivery parameters, for example, **{"message_id":"99b32da9-cd17-4cdf-a286-f6e849cbc364","name":"messageName","message":"HelloWorld","encoding":"none","payload_format":"standard","topic":"messageDown","topic_full_name":"/device/message/down"}**. For details, see [Delivering a Message to a Device](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0059.html).
    - When **task_type** is set to **updateDeviceShadows**: Set device shadow parameters, for example, **{"shadow": [{"service_id":"WaterMeter","desired": {"temperature": "60"}}]}**. For details, see [Configuring Desired Properties in a Device Shadow](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0072.html). Restrictions: 1. The **service_id** and **desired** parameters are mandatory. 2. Up to five service IDs can be configured and each service ID must be unique. 3. The size of the configuration content cannot exceed 10 KB.
  --document_source
    optional    string    body    **Parameter description**: ID of the uploaded batch task file. This parameter is supported when **task_type** is set to **createDevices**, **deleteDevices**, **freezeDevices**, or **unfreezeDevices**. Before using this parameter, call the API for uploading a batch task file to obtain the file ID. For details about file templates, see [Template for batch device registration](https://iot-developer.obs.cn-north-4.myhuaweicloud.com/IoTM/2023-3/BatchCreateDevices_Template.xlsx), [Template for batch device update](https://iot-developer.obs.cn-north-4.myhuaweicloud.com/IoTM/2023-3/BatchUpdateDevices_Template.xlsx), [Template for batch device deletion](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchDeleteDevices_Template.xlsx), [Template for batch device freezing](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchFreezeDevices_Template.xlsx), and [Template for batch device unfreezing](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchUnfreezeDevices_Template.xlsx). If the **targets**, **targets_filter**, and **document_source** parameters are all specified, only one parameter takes effect. The platform uses **targets**, **targets_filter**, and **document_source** in descending order of priority.
  --targets.[N]
    optional    array<string>    body    **Parameter description**: batch task targets. Set this parameter to a device ID list, which can include up to 30,000 device IDs. This parameter is supported when **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **deleteDevices**, **freezeDevices**, **unfreezeDevices**, **createCommands**, **createAsyncCommands**, **updateDeviceShadows**, or **createMessages**. If the **targets**, **targets_filter**, and **document_source** parameters are all specified, only one parameter takes effect. The platform uses **targets**, **targets_filter**, and **document_source** in descending order of priority.
    **Value**: device ID list. The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --targets_filter.{*}
    optional    object    body    **Parameter description**: parameters for filtering task targets. The value is in JSON format (key-value pairs). Supported filter key is **group_ids** and its value is a list of group IDs, for example, **["e495cf17-ff79-4294-8f64-4d367919d665"]**. Devices matching the filter will become the task targets. This parameter is supported when **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **deleteDevices**, **freezeDevices**, **unfreezeDevices**, **createCommands**, **createAsyncCommands**, **updateDeviceShadows**, or **createMessages**. If the **targets**, **targets_filter**, and **document_source** parameters are all specified, only one parameter takes effect. The platform uses **targets**, **targets_filter**, and **document_source** in descending order of priority.
  --task_ext_info
    optional    object    body    **Parameter description**: extended information of batch tasks This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, this parameter is carried in the version information obtaining notification and upgrade notification delivered by the IoT platform.
    **Value**: a maximum of 512 characters.
  --task_mode
    optional    string    body    **Parameter description**: batch task mode. Currently, only the gateway mode is supported. This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, if the device to be upgraded is a child device of a gateway, the version information obtaining notification and upgrade notification delivered by the IoT platform carry **task_id** (ID of the software/firmware upgrade batch task) and **sub_device_count** (number of child devices to be upgraded in a batch task).
    **Value**: **GATEWAY** (gateway mode).
  --task_policy.retry_count
    optional    integer    body    **Parameter description**: number of automatic retries upon failure for subtasks.
    **Value**: This parameter is mandatory if **retry_interval** is specified. Up to five retries are supported.
  --task_policy.retry_interval
    optional    integer    body    **Parameter description**: interval for automatic retries upon failure for subtasks, in minutes.
    **Value**: The maximum value is **1440** (24 hours). If this parameter is not passed, subtasks will not be retried. This parameter is mandatory if **retry_count** is specified.
  --task_policy.schedule_time
    optional    string    body    **Parameter description**: time when the task is executed.
    **Value**: The task is executed within 7 days. If this parameter is not specified, the task is executed immediately. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateBatchTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateBatchTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "Ev8FVvCfOdQDzrFrxSOemiw_aMca",
    "document": {
      "package_ids": [
        "32822e5744a45ede319d2c50"
      ]
    },
    "document_source": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "targets": [
      {}
    ],
    "targets_filter": {
      "{*}": "value"
    },
    "task_ext_info": {},
    "task_mode": "GATEWAY",
    "task_name": "BatchCommandTask",
    "task_policy": {
      "retry_count": 5,
      "retry_interval": 60,
      "schedule_time": "20151212T121212Z"
    },
    "task_type": "softwareUpgrade"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  task_id
    string    Batch task ID. It is allocated by the platform during batch task creation.
  task_name
    string    Batch task name.
  task_type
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
  task_mode
    string    **Parameter description**: batch task mode. Currently, only the gateway mode is supported. This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, if the device to be upgraded is a child device of a gateway, the version information obtaining notification and upgrade notification delivered by the IoT platform carry **task_id** (ID of the software/firmware upgrade batch task) and **sub_device_count** (number of child devices to be upgraded in a batch task).
    **Value**: **GATEWAY** (gateway mode).
  task_ext_info
    object    **Parameter description**: extended information of batch tasks This parameter is supported when **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**. In the software/firmware upgrade scenario, this parameter is carried in the version information obtaining notification and upgrade notification delivered by the IoT platform.
    **Value**: a maximum of 512 characters.
  targets.[N]
    array<string>    Batch task targets. When **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, **deleteDevices**, **freezeDevices**, **unfreezeDevices**, **createCommands**, **createAsyncCommands**, **createMessages**, or **updateDeviceShadows**, set this parameter to a device ID list.
  targets_filter.{*}
    object    Parameters for filtering task targets. The value is in JSON format (key-value pairs). Supported filter key is **group_ids** and its value is a list of group IDs, for example, **["e495cf17-ff79-4294-8f64-4d367919d665"]**. Devices matching the filter will become the task targets.
  document
    object    Task execution data file in JSON format. When **task_type** is set to **softwareUpgrade** or **firmwareUpgrade**, the JSON file contains the key-value pair. Set **key** to **package_id** and **value** to IDs of the software or firmware packages uploaded on the platform. IDs can be obtained from the software library on the platform. When **task_type** is set to **createCommands**, the JSON file contains command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}**. For details, see [Synchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0038.html). When **task_type** is set to **createAsyncCommands**, the JSON file contains command parameters, for example, **{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}**. For details, see [Asynchronous Device Command APIs](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0040.html). When **task_type** is set to **updateDeviceShadows**, the JSON file contains command parameters, for example, **{"shadow": [{"service_id": "WaterMeter","desired": {"temperature": "60"}}]}**. For details, see [Configuring Desired Properties in a Device Shadow](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0072.html).
  task_policy.schedule_time
    string    **Parameter description**: time when the task is executed.
    **Value**: The task is executed within 7 days. If this parameter is not specified, the task is executed immediately. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  task_policy.retry_count
    integer    **Parameter description**: number of automatic retries upon failure for subtasks.
    **Value**: This parameter is mandatory if **retry_interval** is specified. Up to five retries are supported.
  task_policy.retry_interval
    integer    **Parameter description**: interval for automatic retries upon failure for subtasks, in minutes.
    **Value**: The maximum value is **1440** (24 hours). If this parameter is not passed, subtasks will not be retried. This parameter is mandatory if **retry_count** is specified.
  status
    string    (Optional) Batch task status. Options:
    - **Initializing**: The batch task is being initialized.
    - **Waitting**: The batch task is waiting to be executed.
    - **Processing**: The task is being executed.
    - **Success**: The task is executed.
    - **Fail**: The task fails to be executed.
    - **PartialSuccess**: Only some subtasks in the batch task are executed.
    - **Stopped**: The batch task is stopped.
  status_desc
    string    Description of the batch task status (including the error information of the parent task).
  task_progress.total
    integer    Total number of subtasks.
  task_progress.processing
    integer    Number of subtasks that are being executed.
  task_progress.success
    integer    Number of subtasks that are executed.
  task_progress.fail
    integer    Number of subtasks that fail.
  task_progress.waitting
    integer    Number of subtasks to execute.
  task_progress.fail_wait_retry
    integer    Number of subtasks waiting for retry.
  task_progress.stopped
    integer    Number of stopped subtasks.
  task_progress.removed
    integer    Indicates the number of removed subtasks.
  task_progress.device_in_progress
    integer    Indicates the number of processing subtasks for custom device tasks.
  task_progress.rejected
    integer    Indicates the number of rejected subtasks for custom device tasks.
  create_time
    string    Time when the batch task was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
