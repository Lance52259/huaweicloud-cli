# SendCommand

This API is used to send commands.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/send-command`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --device_id
    required    integer    path    Device ID.
  --instance_id
    required    string    path    Instance ID.
  --command_id
    required    integer    body    Command ID. The value is automatically rounded down.
  --is_sync
    required    boolean    body    Whether a command is synchronous. true: synchronous false: asynchronous If the system sends a synchronous command to the device as an MQTT message, it waits for the MQTT response from the device (the timeout interval is 5 seconds by default) and then returns a response. If no response is received from the device within the timeout period, an error message is reported by the interface. If the system sends an asynchronous command to the device, it immediately returns a response without waiting for a response from the device.
  --service_id
    required    integer    body    Service ID. The value is automatically rounded down.
  --requests.[N].parameter_name
    optional    string    body    Request parameter name.
  --requests.[N].parameter_value
    optional    string    body    Request parameter value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA SendCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA SendCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command_id": 0,
    "is_sync": true,
    "requests": [
      {
        "parameter_name": "string",
        "parameter_value": "string"
      }
    ],
    "service_id": 0
  },
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA SendCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-device.sendCommand]. Parameter is [device_id]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
