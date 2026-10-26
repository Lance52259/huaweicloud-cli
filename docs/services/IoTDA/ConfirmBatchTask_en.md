# ConfirmBatchTask

This API is used by an application to confirm the execution of a batch task. This parameter is supported when **task_type** is set to **firmwareUpgrade**, **softwareUpgrade**, or **moduleUpgrade**. This API cannot be called if the task identified by **task_id** has been completed (successful, failed, partially successful, or stopped) or is being stopped. If the request body is **{}**, all subtasks in the waiting state will be confirmed for execution after this API is called.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/batchtasks/{{task_id}}/confirm`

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
    required    string    path    **Parameter description**: Indicates the batch task ID. It is allocated by the platform during batch task creation.
    **Value**: The value can contain a maximum of 24 characters. Only lowercase letters **a** to **f** and digits are allowed.
  --target_ids.[N]
    optional    array<string>    body    Indicates the target set of the batch operation. Max: 100 targets.
  --targets.[N]
    optional    array<string>    body    Indicates the target set of the batch operation. Max: 100 targets. When **task_type** is set to **firmwareUpgrade** or **softwareUpgrade**, set this parameter to **device_id**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ConfirmBatchTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ConfirmBatchTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "target_ids": [
      {}
    ],
    "targets": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ConfirmBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  targets.[N].target
    string    Indicates the batch operation targets.
  targets.[N].status
    string    Indicates the execution result. The value can be **success** or **failure**.
  targets.[N].error_code
    string    Indicates the error code.
  targets.[N].error_msg
    string    Indicates the error description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "targets": [
    {
      "error_code": "IOTDA.014219",
      "error_msg": "Invalid input. The target is not in the task",
      "status": "failure",
      "target": "e495cf17-ff79-4294-8f64-4d367919d665"
    },
    {
      "status": "success",
      "target": "e495cf17-ff79-4294-8f64-4d367919d677"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
