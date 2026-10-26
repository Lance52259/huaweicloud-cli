# ListAsyncCommands

Queries a command (in processing) in the queue of a device. The command status can be **PENDING**, **SENT**, or **DELIVERED**. Note that if a command in the **DELIVERED** status is not updated after a specified period of time (depending on the system configuration), the command will be removed from the queue and changed to a historical command.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, which is provided only for the IoT Stage service.
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the command is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --command_name
    optional    string    query    **Parameter description**: command name.
  --end_time
    optional    string    query    **Parameter description**: records of command delivered before **endTime** are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --limit
    optional    integer    query    **Parameter description**: number of records to be displayed on each page. The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
  --start_time
    optional    string    query    **Parameter description**: records of command delivered after **startTime** are queried. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  --status
    optional    string    query    **Parameter description**: command status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListAsyncCommands --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListAsyncCommands --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  },
  "query": {
    "command_name": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListAsyncCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  commands.[N].device_id
    string    A unique device ID is allocated by the platform during device registration.
  commands.[N].command_id
    string    Device command ID, which is unique and is allocated by the platform during command delivery.
  commands.[N].service_id
    string    ID of the device service that the device command belongs to, which is defined in the product model associated with the device.
  commands.[N].command_name
    string    Command name, which is defined in the product model associated with the device.
  commands.[N].expire_time
    integer    Duration for the platform to cache commands, in seconds.
  commands.[N].status
    string    Command status.
    **PENDING**: The command is not delivered and is cached on the platform.
    **EXPIRED**: The command has expired, that is, the cache time exceeds the value of **expire_time**.
    **SENT**: The command is being delivered.
    **DELIVERED**: The command has been delivered.
    **SUCCESSFUL**: The command has been executed.
    **FAILED**: The command fails to be executed.
    **TIMEOUT**: After a command is delivered, no response is received from the device or the response times out.
  commands.[N].created_time
    string    UTC time when the command was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  commands.[N].sent_time
    string    UTC time when the platform sent the command. If the command was sent immediately, the value was the same as the command creation time. If the command had been cached, the value was the time when the command was actually sent. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  commands.[N].delivered_time
    string    UTC time when the device received the command. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  commands.[N].send_strategy
    string    Delivery policy. **immediately** indicates that the command is delivered immediately. **delay** indicates that the command is cached and delivered when the device reports data or goes online.
  commands.[N].response_time
    string    UTC time when the device responded to the command. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  page.count
    integer    Total number of records that meet the filter criteria.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commands": [
    {
      "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
      "command_name": "ON_OFF",
      "created_time": "20151212T121212Z",
      "delivered_time": "20151212T131212Z",
      "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "expire_time": 0,
      "response_time": "20151212T131212Z",
      "send_strategy": "immediately",
      "sent_time": "20151212T121212Z",
      "service_id": "Switch",
      "status": "PENDING"
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
