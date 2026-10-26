# CreateJobV3

Create a job.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v3/jobs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --certsn
    required    string    query    cert serial number.
  --noise
    required    string    query    encrypted ciphertext.
  --notifyTime
    required    string    query    callback time(OneCompleted, OneSuccess, OneFailed, OneTimedOut, Never, AllCompleted)
  --timestamp
    required    integer    query    time to send operation request.
  --verifyUrl
    required    string    query    callback server address, use HTTPS protocol.
  --ciInstanceId
    optional    string    body    Indicates the Resource Instance ID.The maximum length is 36 characters.
  --ciType
    optional    string    body    Indicates the Resource type.The maximum length is 64 characters.
  --executeMode
    optional    string    body    Indicates the execution mode.The options are as follows:
    * manual (manual execution)
    * once   (one-time execution)
    * repeat (periodical execution)
  --executeNow
    optional    boolean    body    Indicates whether to execute the task immediately.
  --executeSingle
    optional    boolean    body    Indicates whether the orchestration is executed independently(Operations do not use this param).
  --frequency
    optional    string    body    This parameter is mandatory when executeMode is set to repeat. The options are as follows:
    *  hour
    *  day
    *  week
    *  month
  --fretime
    optional    integer    body    Indicates the frequency and times.This parameter is mandatory when executeMode is set to repeat. The value ranges are as follows:
    *  1 to 23 when frequency is set to hour
    *  1 to 31 when frequency is set to day
    *  1 to 4 when frequency is set to week
    *  1, 2, 3, 4, or 6 when frequency is set to month
  --jobType
    optional    string    body    Indicates the job type.The options are as follows:
    *  operation
    *  workflow
  --name
    optional    string    body    Indicates the job name.The maximum length is 256 characters.
  --operationId
    optional    string    body    Indicates the operation ID.The maximum length is 64 characters.
  --params.[N].datatype
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --params.[N].fileName
    optional    string    body    Indicates the file name.The maximum length is 256 characters.
  --params.[N].hide
    optional    boolean    body    Indicates whether to hide the parameter.
  --params.[N].mandatory
    optional    boolean    body    Indicates whether the parameter is mandatory.
  --params.[N].paramDesc
    optional    string    body    Indicates the parameter description.The maximum length is 256 characters.
  --params.[N].paramId
    optional    string    body    Indicates the parameter ID.The maximum length is 12 characters.
  --params.[N].paramName
    optional    string    body    Indicates the parameter name.The maximum length is 64 characters.
  --params.[N].paramSeq
    optional    integer    body    Indicates the parameter sequence number.
  --params.[N].paramType
    optional    string    body    Indicates the parameter type.The options are as follows:
    *  text
    *  file
    *  device
    *  date
    *  enum
  --params.[N].paramValue
    optional    string    body    Indicates the parameter value.The maximum length is 5000 characters.
  --params.[N].paramValueExt.[N].{*}
    optional    string    body    Parameter extension information. File parameters include the file name and ID. Enumerated parameters include the enumerated name and ID. Device parameters include the device name, ID, type, IP address, and status.
  --params.[N].paramValueObtainType
    optional    integer    body    Indicates the method of obtaining parameter value, default value is 0. The options are as follows:
    * 0  (fixed value)
    * 1  (mapping from trigger event parameters)
  --params.[N].validateRule
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --regionIds.[N]
    optional    array<string>    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --remark
    optional    string    body    Indicates the remark.The maximum length is 128 characters.
  --sameParams
    optional    boolean    body    This parameter can be set to true (all targets share the same input parameters).
  --startTime
    optional    integer    body    Indicates the start time.This parameter is mandatory when executeMode is set to once or repeat and the execution time must be later than the current time.
  --targets.[N].agentId
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].id
    optional    string    body    Indicates the ID of an execution target.The maximum length is 128 characters.
  --targets.[N].ip
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].name
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].params.[N].datatype
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].params.[N].fileName
    optional    string    body    Indicates the file name.The maximum length is 256 characters.
  --targets.[N].params.[N].hide
    optional    boolean    body    Indicates whether to hide the parameter.
  --targets.[N].params.[N].mandatory
    optional    boolean    body    Indicates whether the parameter is mandatory.
  --targets.[N].params.[N].paramDesc
    optional    string    body    Indicates the parameter description.The maximum length is 256 characters.
  --targets.[N].params.[N].paramId
    optional    string    body    Indicates the parameter ID.The maximum length is 12 characters.
  --targets.[N].params.[N].paramName
    optional    string    body    Indicates the parameter name.The maximum length is 64 characters.
  --targets.[N].params.[N].paramSeq
    optional    integer    body    Indicates the parameter sequence number.
  --targets.[N].params.[N].paramType
    optional    string    body    Indicates the parameter type.The options are as follows:
    *  text
    *  file
    *  device
    *  date
    *  enum
  --targets.[N].params.[N].paramValue
    optional    string    body    Indicates the parameter value.The maximum length is 5000 characters.
  --targets.[N].params.[N].paramValueExt.[N].{*}
    optional    string    body    Parameter extension information. File parameters include the file name and ID. Enumerated parameters include the enumerated name and ID. Device parameters include the device name, ID, type, IP address, and status.
  --targets.[N].params.[N].paramValueObtainType
    optional    integer    body    Indicates the method of obtaining parameter value, default value is 0. The options are as follows:
    * 0  (fixed value)
    * 1  (mapping from trigger event parameters)
  --targets.[N].params.[N].validateRule
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].regionId
    optional    string    body    BizRegionId of an execution target.The maximum length is 64 characters.
  --targets.[N].taskStatus
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --targets.[N].type
    optional    string    body    This parameter is discarded and is not recommended. To use it, contact Huawei engineers.
  --triggerEvents.[N].alarmGroupId
    optional    string    body    Alarm group ID. The value contains a maximum of 128 characters.
  --triggerEvents.[N].alarmId
    optional    string    body    Alarm ID. The value contains a maximum of 128 characters.
  --triggerEvents.[N].eventType
    optional    string    body    Triggering event type. The value contains a maximum of 128 characters. The options are as follows:
    * alarm: alarm
  --workflowExecuteMode
    optional    string    body    Indicates the Execute Mode(Operations do not use this param):
    * NONBLOCK  (Do not suspend when execution is abnormal)
    * BLOCK     (Suspend upon execution exception)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateJobV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateJobV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ciInstanceId": "value",
    "ciType": "value",
    "executeMode": "value",
    "executeNow": true,
    "executeSingle": true,
    "frequency": "value",
    "fretime": 1,
    "jobType": "value",
    "name": "value",
    "operationId": "value",
    "params": [
      {
        "datatype": "value",
        "fileName": "value",
        "hide": true,
        "mandatory": true,
        "paramDesc": "value",
        "paramId": "value",
        "paramName": "value",
        "paramSeq": 1,
        "paramType": "value",
        "paramValue": "value",
        "paramValueExt": [
          {
            "{*}": "value"
          }
        ],
        "paramValueObtainType": 1,
        "validateRule": "value"
      }
    ],
    "regionIds": [
      {}
    ],
    "remark": "value",
    "sameParams": true,
    "startTime": 1,
    "targets": [
      {
        "agentId": "value",
        "id": "value",
        "ip": "value",
        "name": "value",
        "params": [
          {
            "datatype": "value",
            "fileName": "value",
            "hide": true,
            "mandatory": true,
            "paramDesc": "value",
            "paramId": "value",
            "paramName": "value",
            "paramSeq": 1,
            "paramType": "value",
            "paramValue": "value",
            "paramValueExt": [
              {
                "{*}": "value"
              }
            ],
            "paramValueObtainType": 1,
            "validateRule": "value"
          }
        ],
        "regionId": "value",
        "taskStatus": "value",
        "type": "value"
      }
    ],
    "triggerEvents": [
      {
        "alarmGroupId": "value",
        "alarmId": "value",
        "eventType": "value"
      }
    ],
    "workflowExecuteMode": "value"
  },
  "query": {
    "certsn": "value",
    "noise": "value",
    "notifyTime": "value",
    "timestamp": 1,
    "verifyUrl": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateJobV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "detail": {
    "xx": "xx"
  },
  "id": "5097676E5AB14F64A6BD1AA1510297D2",
  "message": "",
  "success": true
}
```

## Common Error Codes

No built-in error code data for this service.
