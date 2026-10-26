# ReportReasons

This interface is used to report possible causes and troubleshooting suggestions of an alarm. If a
record does not exist, add it. If a record exists, update the record.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99%|
|Availability|Tier1|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|5 tps|
|Throughput(small)|5 tps|
|Throughput(medium)|5 tps|
|Throughput(large)|5 tps|
|TP50 request delay|150 ms|
|TP99.9 request delay|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/fault/v1/alarm-reasons`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].alarmId
    required    string    body    Indicates the alarm ID. An alarm ID is unique in a driver.
  --[N].operationType
    required    integer    body    Indicates the operation type. (Extended attributes)
  --[N].alarmGroupId
    optional    string    body    Indicates the alarm group ID. The group ID must comply with the SingleEMS integration specifications. (Note: For compatibility purposes, if the reporter does not set this field, originSystemType is used by the alarm service instead, choose between the two.)
  --[N].causes
    optional    string    body    Indicates the alarm cause. If this parameter is not set, the value is empty by default. (Note: Choose one of the causes and the repairAction, or fill in both)
  --[N].defineField
    optional    integer    body    Indicates the field definition.
  --[N].description
    optional    string    body    Indicates the alarm description.
  --[N].expFormat
    optional    string    body    Indicates the combination format of special fields.
  --[N].originSystemType
    optional    string    body    Indicates the source system type. (Note: If a device rather than a system is interconnected, this parameter indicates the device type, with alarmGroupId, choose between the two).
  --[N].reasonId
    optional    integer    body    Indicates the alarm cause ID. This field indicates the cause of an alarm. An alarm may have multiple causes. This field is used to identify the cause of the alarm. The cause description and troubleshooting suggestions are saved in the help information table of static information. If this parameter is not set, the value 0 is used by default.
  --[N].repairAction
    optional    string    body    Indicates the troubleshooting suggestions. If this parameter is not set, the value is empty by default. (Note: Choose one of the causes and the repairAction, or fill in both)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ReportReasons --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportReasons --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarmGroupId": "value",
    "alarmId": "value",
    "causes": "value",
    "defineField": 1,
    "description": "value",
    "expFormat": "value",
    "operationType": 1,
    "originSystemType": "value",
    "reasonId": 1,
    "repairAction": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ReportReasons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
