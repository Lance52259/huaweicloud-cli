# ReportAlarms

This interface is used to report alarms or events.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99.99%|
|Availability|Tier4|
|Data consistency|Strong consistency|
|Throughput(tiny2)|10 tps|
|Throughput(small)|10 tps|
|Throughput(medium)|10 tps|
|Throughput(large)|10 tps|
|TP50 request delay|150 ms|
|TP99.9 request delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/fault/v1/alarms`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].ackUser
    optional    string    body    -
  --[N].ackUtc
    optional    integer    body    -
  --[N].acked
    optional    integer    body    -
  --[N].additionalInformation
    optional    string    body    -
  --[N].address
    optional    string    body    -
  --[N].affectedService
    optional    string    body    -
  --[N].alarmDurationTime
    optional    string    body    -
  --[N].alarmEffect
    optional    string    body    -
  --[N].alarmGroupId
    optional    string    body    -
  --[N].alarmId
    optional    string    body    -
  --[N].alarmName
    optional    string    body    -
  --[N].arriveUtc
    optional    integer    body    -
  --[N].azoneName
    optional    string    body    -
  --[N].backupStatus
    optional    integer    body    -
  --[N].category
    optional    integer    body    -
  --[N].causes
    optional    string    body    -
  --[N].changeFlag
    optional    integer    body    -
  --[N].clearCategory
    optional    integer    body    -
  --[N].clearDst
    optional    integer    body    -
  --[N].clearTime
    optional    integer    body    -
  --[N].clearType
    optional    string    body    -
  --[N].clearUser
    optional    string    body    -
  --[N].clearUtc
    optional    integer    body    -
  --[N].cleared
    optional    integer    body    -
  --[N].comment
    optional    string    body    -
  --[N].commentUser
    optional    string    body    -
  --[N].commentUtc
    optional    integer    body    -
  --[N].corrGroupId
    optional    string    body    -
  --[N].count
    optional    integer    body    -
  --[N].csn
    optional    integer    body    -
  --[N].dcName
    optional    string    body    -
  --[N].deviceTypeId
    optional    string    body    -
  --[N].domain
    optional    string    body    -
  --[N].eventType
    optional    integer    body    -
  --[N].extParams.{*}
    optional    string    body    -
  --[N].firstOccurCsn
    optional    integer    body    -
  --[N].identifier
    optional    integer    body    -
  --[N].invalidated
    optional    integer    body    -
  --[N].isLink
    optional    boolean    body    -
  --[N].latestOccurDst
    optional    integer    body    -
  --[N].latestOccurTime
    optional    integer    body    -
  --[N].latestOccurUtc
    optional    integer    body    -
  --[N].location
    optional    string    body    -
  --[N].logicalRegionId
    optional    string    body    -
  --[N].logicalRegionName
    optional    string    body    -
  --[N].manufacturer
    optional    string    body    -
  --[N].matchKey
    optional    string    body    -
  --[N].meCategory
    optional    string    body    -
  --[N].meDn
    optional    string    body    -
  --[N].meName
    optional    string    body    -
  --[N].meType
    optional    string    body    -
  --[N].mergeKey
    optional    string    body    -
  --[N].moc
    optional    string    body    -
  --[N].moi
    optional    string    body    -
  --[N].nativeMeDn
    optional    string    body    -
  --[N].notifyStatus
    optional    integer    body    -
  --[N].occurDst
    optional    integer    body    -
  --[N].occurTime
    optional    integer    body    -
  --[N].occurUtc
    optional    integer    body    -
  --[N].originSystem
    optional    string    body    -
  --[N].originSystemId
    optional    string    body    -
  --[N].originSystemType
    optional    string    body    -
  --[N].probableCause
    optional    string    body    -
  --[N].productName
    optional    string    body    -
  --[N].reasonId
    optional    integer    body    -
  --[N].region
    optional    string    body    -
  --[N].regionId
    optional    string    body    -
  --[N].repairAction
    optional    string    body    -
  --[N].resPoolName
    optional    string    body    -
  --[N].rootCsn
    optional    string    body    -
  --[N].ruleName
    optional    string    body    -
  --[N].serviceAffectedType
    optional    integer    body    -
  --[N].severity
    optional    integer    body    -
  --[N].specialAlarmStatus
    optional    integer    body    -
  --[N].subRootCsn
    optional    string    body    -
  --[N].tenant
    optional    string    body    -
  --[N].tenantId
    optional    string    body    -
  --[N].userData
    optional    string    body    -
  --[N].vdcId
    optional    string    body    -
  --[N].vdcName
    optional    string    body    -
  --[N].version
    optional    integer    body    -
  --[N].workOrderDesc
    optional    string    body    -
  --[N].workOrderId
    optional    string    body    -
  --[N].workOrderSender
    optional    string    body    -
  --[N].workOrderStatus
    optional    string    body    -
  --[N].workOrderType
    optional    integer    body    -
  --[N].workOrderUtc
    optional    integer    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ReportAlarms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportAlarms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ackUser": "value",
    "ackUtc": 1,
    "acked": 1,
    "additionalInformation": "value",
    "address": "value",
    "affectedService": "value",
    "alarmDurationTime": "value",
    "alarmEffect": "value",
    "alarmGroupId": "value",
    "alarmId": "value",
    "alarmName": "value",
    "arriveUtc": 1,
    "azoneName": "value",
    "backupStatus": 1,
    "category": 1,
    "causes": "value",
    "changeFlag": 1,
    "clearCategory": 1,
    "clearDst": 1,
    "clearTime": 1,
    "clearType": "value",
    "clearUser": "value",
    "clearUtc": 1,
    "cleared": 1,
    "comment": "value",
    "commentUser": "value",
    "commentUtc": 1,
    "corrGroupId": "value",
    "count": 1,
    "csn": 1,
    "dcName": "value",
    "deviceTypeId": "value",
    "domain": "value",
    "eventType": 1,
    "extParams": {
      "{*}": "value"
    },
    "firstOccurCsn": 1,
    "identifier": 1,
    "invalidated": 1,
    "isLink": true,
    "latestOccurDst": 1,
    "latestOccurTime": 1,
    "latestOccurUtc": 1,
    "location": "value",
    "logicalRegionId": "value",
    "logicalRegionName": "value",
    "manufacturer": "value",
    "matchKey": "value",
    "meCategory": "value",
    "meDn": "value",
    "meName": "value",
    "meType": "value",
    "mergeKey": "value",
    "moc": "value",
    "moi": "value",
    "nativeMeDn": "value",
    "notifyStatus": 1,
    "occurDst": 1,
    "occurTime": 1,
    "occurUtc": 1,
    "originSystem": "value",
    "originSystemId": "value",
    "originSystemType": "value",
    "probableCause": "value",
    "productName": "value",
    "reasonId": 1,
    "region": "value",
    "regionId": "value",
    "repairAction": "value",
    "resPoolName": "value",
    "rootCsn": "value",
    "ruleName": "value",
    "serviceAffectedType": 1,
    "severity": 1,
    "specialAlarmStatus": 1,
    "subRootCsn": "value",
    "tenant": "value",
    "tenantId": "value",
    "userData": "value",
    "vdcId": "value",
    "vdcName": "value",
    "version": 1,
    "workOrderDesc": "value",
    "workOrderId": "value",
    "workOrderSender": "value",
    "workOrderStatus": "value",
    "workOrderType": 1,
    "workOrderUtc": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ReportAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
