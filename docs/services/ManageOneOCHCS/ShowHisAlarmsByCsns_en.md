# ShowHisAlarmsByCsns

This interface is used to query information on historical or current alarms with specified SNs.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99%|
|Availability|Tier1|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|1 tps|
|Throughput(small)|1 tps|
|Throughput(medium)|1 tps|
|Throughput(large)|1 tps|
|TP50 request delay|5000 ms|
|TP99.9 request delay|15000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/fault/v1/history-alarms`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --csns.[N]
    required    array<integer>    query    SNs of alarms to be queried. It is recommended that the number of SNs be less than or equal to 200.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowHisAlarmsByCsns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowHisAlarmsByCsns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "csns.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowHisAlarmsByCsns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "ackDst": 0,
    "ackUser": "\u003cSystem operator\u003e",
    "ackUtc": 1502779186375,
    "acked": 1,
    "additionalInformation": "",
    "address": "10.13.21.86",
    "affectedService": "",
    "aggrGroupId": "",
    "aggrRootCsn": "",
    "aggrStatus": 0,
    "alarmGroupId": "OSS",
    "alarmId": "100502",
    "alarmName": "System Connectivity Test Failure Alarm",
    "arriveUtc": 1502769208224,
    "azoneId": 0,
    "azoneName": "",
    "backedupOnSource": 0,
    "backupStatus": 0,
    "category": 2,
    "changeFlag": 3,
    "changedFields": [],
    "ckSource": 0,
    "clearCategory": 2,
    "clearDst": 0,
    "clearMatchStrategy": 12,
    "clearTime": 0,
    "clearType": 0,
    "clearUser": "\u003cSystem operator\u003e",
    "clearUtc": 1502779186375,
    "cleared": 1,
    "comment": "",
    "commentUser": "",
    "commentUtc": 0,
    "corrGroupId": "",
    "count": 2936,
    "csn": 8322684,
    "dcId": "0",
    "dcName": "",
    "deviceTypeId": "100",
    "domain": "",
    "domainSubnetId": "",
    "endUtc": 1502779186375,
    "eventType": 3,
    "extParams": {
      "STR256_EXT_5": "0",
      "STR512_EXT_0": "0",
      "STR512_EXT_1": "0",
      "kpiName": "",
      "kpiValue": "",
      "rcaGroupId": "",
      "rcaResult": "0",
      "rcaRuleName": "",
      "thresholdType": "",
      "thresholdValue": ""
    },
    "firstOccurDst": 0,
    "firstOccurTime": 0,
    "firstOccurUtc": 1502618000156,
    "identifier": 0,
    "invalidated": 0,
    "latestOccurDst": 0,
    "latestOccurTime": 0,
    "latestOccurUtc": 1502769208201,
    "locParseFlag": 0,
    "logicalRegionId": 0,
    "logicalRegionName": "",
    "manufacturer": "Sample co., ltd",
    "matchKey": "OSS_RCAccessConfigService_4793705347922185224",
    "meCategory": "system",
    "meDn": 4793705347922185000,
    "meName": "mufantest3",
    "meType": "SYSTEM",
    "mergeGroupId": 8097313,
    "mergeKey": "",
    "merged": 2,
    "moDn": "OS=1",
    "moc": "",
    "moi": "Service = DriverManagement, Product Name = ACWAN, System Name = mufantest3, IP Address = 10.13.21.86",
    "nativeMeDn": "10.13.21.86",
    "nativeMoDn": "",
    "nativeMoName": "",
    "occurDst": 0,
    "occurTime": 0,
    "occurUtc": 1502618000156,
    "originSystem": "OSS",
    "originSystemId": "0",
    "originSystemName": "OSS",
    "originSystemType": "OSS",
    "ownerUID": "",
    "probableCause": "The connectivity test failed. 1. The IP address or port information of the connected system is incorrect. 2. The connected system parameters are incorrect, such as the user name and password. 3. The network is faulty. Check the network connectivity. 4. The connected system is faulty. Check whether the connected system is normal.",
    "productName": "ACWAN",
    "reasonId": 0,
    "region": "Global",
    "regionId": "1",
    "reportNorth": 0,
    "resGroupId": 0,
    "resPoolId": 0,
    "resPoolName": "",
    "rootCsn": "",
    "ruleName": "",
    "serviceAffectedType": 0,
    "severity": 2,
    "shardId": 1,
    "specialAlarmStatus": 0,
    "subCsn": 0,
    "subRootCsn": "",
    "svcGroupId": "",
    "tenant": "",
    "tenantId": "",
    "userData": "",
    "vdcId": "",
    "vdcName": "",
    "version": 1483938,
    "workOrderId": "",
    "workOrderSender": "",
    "workOrderStatus": "0",
    "workOrderUtc": 0
  },
  {
    "ackDst": 0,
    "ackUser": "\u003cSystem operator\u003e",
    "ackUtc": 1502779186557,
    "acked": 1,
    "additionalInformation": "",
    "address": "10.13.21.86",
    "affectedService": "",
    "aggrGroupId": "",
    "aggrRootCsn": "",
    "aggrStatus": 0,
    "alarmGroupId": "OSS",
    "alarmId": "100502",
    "alarmName": "System Connectivity Test Failure Alarm",
    "arriveUtc": 1502769238603,
    "azoneId": 0,
    "azoneName": "",
    "backedupOnSource": 0,
    "backupStatus": 0,
    "category": 2,
    "changeFlag": 3,
    "changedFields": [],
    "ckSource": 0,
    "clearCategory": 2,
    "clearDst": 0,
    "clearMatchStrategy": 12,
    "clearTime": 0,
    "clearType": 0,
    "clearUser": "\u003cSystem operator\u003e",
    "clearUtc": 1502779186557,
    "cleared": 1,
    "comment": "",
    "commentUser": "",
    "commentUtc": 0,
    "corrGroupId": "",
    "count": 2937,
    "csn": 8322695,
    "dcId": "0",
    "dcName": "",
    "deviceTypeId": "100",
    "domain": "",
    "domainSubnetId": "",
    "endUtc": 1502779186557,
    "eventType": 3,
    "extParams": {
      "STR256_EXT_5": "0",
      "STR512_EXT_0": "0",
      "STR512_EXT_1": "0",
      "kpiName": "",
      "kpiValue": "",
      "rcaGroupId": "",
      "rcaResult": "0",
      "rcaRuleName": "",
      "thresholdType": "",
      "thresholdValue": ""
    },
    "firstOccurDst": 0,
    "firstOccurTime": 0,
    "firstOccurUtc": 1502618000156,
    "identifier": 0,
    "invalidated": 0,
    "latestOccurDst": 0,
    "latestOccurTime": 0,
    "latestOccurUtc": 1502769238590,
    "locParseFlag": 0,
    "logicalRegionId": 0,
    "logicalRegionName": "",
    "manufacturer": "Sample co., ltd",
    "matchKey": "OSS_RCAccessConfigService_4793705347922185224",
    "meCategory": "system",
    "meDn": 4793705347922185000,
    "meName": "mufantest3",
    "meType": "SYSTEM",
    "mergeGroupId": 8097313,
    "mergeKey": "",
    "merged": 2,
    "moDn": "OS=1",
    "moc": "",
    "moi": "Service = DriverManagement, Product Name = ACWAN, System Name = mufantest3, IP Address = 10.13.21.86",
    "nativeMeDn": "10.13.21.86",
    "nativeMoDn": "",
    "nativeMoName": "",
    "occurDst": 0,
    "occurTime": 0,
    "occurUtc": 1502618000156,
    "originSystem": "OSS",
    "originSystemId": "0",
    "originSystemName": "OSS",
    "originSystemType": "OSS",
    "ownerUID": "",
    "probableCause": "The connectivity test failed. 1. The IP address or port information of the connected system is incorrect. 2. The connected system parameters are incorrect, such as the user name and password. 3. The network is faulty. Check the network connectivity. 4. The connected system is faulty. Check whether the connected system is normal.",
    "productName": "ACWAN",
    "reasonId": 0,
    "region": "Global",
    "regionId": "1",
    "reportNorth": 0,
    "resGroupId": 0,
    "resPoolId": 0,
    "resPoolName": "",
    "rootCsn": "",
    "ruleName": "",
    "serviceAffectedType": 0,
    "severity": 2,
    "shardId": 1,
    "specialAlarmStatus": 0,
    "subCsn": 0,
    "subRootCsn": "",
    "svcGroupId": "",
    "tenant": "",
    "tenantId": "",
    "userData": "",
    "vdcId": "",
    "vdcName": "",
    "version": 1483938,
    "workOrderId": "",
    "workOrderSender": "",
    "workOrderStatus": "0",
    "workOrderUtc": 0
  }
]
```

## Common Error Codes

No built-in error code data for this service.
