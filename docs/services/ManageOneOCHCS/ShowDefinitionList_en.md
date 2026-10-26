# ShowDefinitionList

This interface is used to querying an alarm definition list.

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
|TP99.9 request delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/fault/v1/alarm-definitions/list`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --alarmGroupIds.[N]
    optional    array<string>    body    Indicates the alarm group ID. The group ID must comply with the SingleEMS integration specifications. (Note: This field is mandatory. For compatibility purposes, if the reporter does not set this field, originSystemType is used by the alarm service instead.)
  --category
    optional    integer    body    Indicates alarms or events. The options are as follows:
    * 0: All
    * 1: Alarm
    * 2: Event (Note: The field can be left blank. When the level condition is empty, the alarm definitions of all category that meet other.)
  --clearCategory
    optional    integer    body    Indicates the alarm clearance mode. The options are ADMC and ADAC.
  --eventTypes.[N]
    optional    array<integer>    body    Indicates the event types criteria array. (Note: The field can be empty. If the level condition is empty, the alarm definitions of all event types that meet other conditions are queried.)
  --keys.[N].alarmGroupId
    optional    string    body    Indicates the alarm group ID. The group ID must comply with the SingleEMS integration specifications. (Note:This field is mandatory. For compatibility purposes, if the reporter does not set this field, originSystemType is used by the alarm service instead.)
  --keys.[N].alarmId
    optional    string    body    Indicates the alarm ID.(This field is mandatory for the service.)
  --keys.[N].originSystemType
    optional    string    body    Indicates the type of the source system. (When alarmGroupIds is not set, originSystemTypes is used as the alarmGroupIds condition.)
  --limit
    optional    integer    body    Indicates the page size. (Note: Default value of limit is 0)
  --offset
    optional    integer    body    Indicates the start position of the query. The value starts from 0. (Note: Default value of offset is 0)
  --originSystemTypes.[N]
    optional    array<string>    body    Indicates the type array of the source system. (When alarmGroupIds is not set, originSystemTypes is used as the alarmGroupIds condition.)
  --searchKey
    optional    string    body    Indicates the keywords of alarm names for fuzzy match. (Note: The field can be empty. If the level condition is empty, all alarm definitions meeting other conditions are queried.)
  --severities.[N]
    optional    array<integer>    body    Indicates the alarm severity criteria array. The options are as follows:
    * 1: Critical
    * 2: Major
    * 3: Minor
    * 4: Suggestion (Note: The field can be left blank. When the level condition is empty, the alarm definitions of all levels that meet other.)
  --sortedFieldList.[N].order
    optional    integer    body    Sorting order. 0 indicates ascending order and 1 indicates descending order.
  --sortedFieldList.[N].sortedField
    optional    string    body    Sorting field, such as alarmId, alarmName, alarmGroupName, and category.
  --useRedefinedName
    optional    boolean    body    Indicates whether the redefined name is used. (Note: Default value of useRedefinedName is false)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowDefinitionList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowDefinitionList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarmGroupIds": [
      {}
    ],
    "category": 1,
    "clearCategory": 1,
    "eventTypes": [
      {}
    ],
    "keys": [
      {
        "alarmGroupId": "value",
        "alarmId": "value",
        "originSystemType": "value"
      }
    ],
    "limit": 1,
    "offset": 1,
    "originSystemTypes": [
      {}
    ],
    "searchKey": "value",
    "severities": [
      {}
    ],
    "sortedFieldList": [
      {
        "order": 1,
        "sortedField": "value"
      }
    ],
    "useRedefinedName": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowDefinitionList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "definitions": [
    {
      "alarmGroupId": "100000",
      "alarmId": "1100230",
      "alarmName": "VER_MISMATCH",
      "category": 1,
      "description": "VER_MISMATCH",
      "eventType": 2,
      "originSystemType": "XXX",
      "severity": 1
    },
    {
      "alarmGroupId": "100000",
      "alarmId": "3068078",
      "alarmName": "FAN_FAULT",
      "category": 1,
      "description": "FAN_FAULT",
      "eventType": 2,
      "originSystemType": "XXX",
      "severity": 3
    }
  ],
  "limit": 2,
  "offset": 0,
  "totalCount": 5346
}
```

## Common Error Codes

No built-in error code data for this service.
