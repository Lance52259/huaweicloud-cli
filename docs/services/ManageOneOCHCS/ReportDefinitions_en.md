# ReportDefinitions

This interface is used to report alarm definitions. If a definition record does not exist, add it.
If a record exists, update the record.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99.90%|
|Availability|Tier2|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|5 tps|
|Throughput(small)|5 tps|
|Throughput(medium)|5 tps|
|Throughput(large)|5 tps|
|TP50 request delay|150 ms|
|TP99.9 request delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/fault/v1/alarm-definitions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].alarmGroupId
    optional    string    body    ID of an alarm group. The group ID must comply with the SingleEMS integration specifications. (Note: This field is mandatory. For compatibility purposes, if the reporter does not set this field, originSystemType is used by the alarm service instead.)
  --[N].alarmGroupName
    optional    string    body    Indicates the alarm group name. If this parameter is not set, alarmGroupId is used instead.
  --[N].alarmId
    optional    string    body    Indicates the alarm ID, which is unique in a driver.
  --[N].alarmName
    optional    string    body    Indicates the alarm name. (Note: This field is mandatory. For compatibility purposes, if the reporter does not set this field, alarmId is used by the alarm service instead.)
  --[N].category
    optional    integer    body    Indicates the alarm or event. The options are as follows:
    * 1: Alarm
    * 2: Event
  --[N].clearCategory
    optional    integer    body    Indicates the alarm clearance category. The options are as follows:
    * 0 default
    * 1 auto clear
    * 2 manual clear
  --[N].clearStrategy
    optional    integer    body    Indicates the alarm clearance policy.
  --[N].description
    optional    string    body    Indicates the alarm description.
  --[N].domainType
    optional    integer    body    Alarm domain.
  --[N].eventType
    optional    integer    body    Indicates the event type.
  --[N].originSystemType
    optional    string    body    Indicates the type of the source system. (Note: If a device rather than a system is interconnected, this parameter indicates the type ID of a device.)
  --[N].reasonType
    optional    integer    body    Indicates the cause type.
  --[N].relativeAlmId
    optional    integer    body    Indicates the relative alarm identity.
  --[N].service
    optional    string    body    Service to which the static information belongs.
  --[N].severity
    optional    integer    body    Indicates the alarm severity. The options are as follows:
    * 1: Critical
    * 2: Major
    * 3: Minor
    * 4: Suggestion
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ReportDefinitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportDefinitions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarmGroupId": "value",
    "alarmGroupName": "value",
    "alarmId": "value",
    "alarmName": "value",
    "category": 1,
    "clearCategory": 1,
    "clearStrategy": 1,
    "description": "value",
    "domainType": 1,
    "eventType": 1,
    "originSystemType": "value",
    "reasonType": 1,
    "relativeAlmId": 1,
    "service": "value",
    "severity": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ReportDefinitions --cli-profile=profileName --cli-jsonInput=request.json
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
