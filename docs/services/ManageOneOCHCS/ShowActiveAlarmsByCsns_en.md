# ShowActiveAlarmsByCsns

This interface is used to query information on current alarms with specified SNs.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99.95%|
|Availability|Tier3|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|3 tps|
|Throughput(small)|3 tps|
|Throughput(medium)|3 tps|
|Throughput(large)|3 tps|
|TP50 request delay|500 ms|
|TP99.9 request delay|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/fault/v1/current-alarms`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --csns.[N]
    optional    array<integer>    query    SNs of alarms to be queried. It is recommended that the number of SNs be less than or equal to 200. The alarm inquired is empty with the default value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --skeleton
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
hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "ackDst": 0,
    "ackUser": "",
    "ackUtc": 0,
    "acked": 0,
    "additionalInformation": "TestFrame Alarm",
    "address": "809698.809698.809698.809698",
    "affectedService": "iEMP",
    "aggrGroupId": "",
    "aggrRootCsn": "",
    "aggrStatus": 0,
    "alarmGroupId": "100000",
    "alarmId": "10001",
    "alarmName": "Hot Start",
    "arriveUtc": 1502777173463,
    "azoneId": 1,
    "azoneName": "1",
    "backedupOnSource": 0,
    "backupStatus": 0,
    "category": 1,
    "changeFlag": 1,
    "changedFields": [],
    "ckSource": 0,
    "clearCategory": 1,
    "clearDst": 0,
    "clearMatchStrategy": 12,
    "clearTime": 0,
    "clearType": 0,
    "clearUser": "",
    "clearUtc": 0,
    "cleared": 0,
    "comment": "",
    "commentUser": "",
    "commentUtc": 0,
    "corrGroupId": "",
    "count": 1,
    "csn": 8328975,
    "dcId": "",
    "dcName": "",
    "deviceTypeId": "100",
    "domain": "RAN-2G",
    "domainSubnetId": "",
    "endUtc": 1502777173323,
    "eventType": 8,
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
    "firstOccurUtc": 1502777173323,
    "identifier": 0,
    "invalidated": 0,
    "latestOccurDst": 0,
    "latestOccurTime": 0,
    "latestOccurUtc": 1502777173323,
    "locParseFlag": 0,
    "logicalRegionId": 1,
    "logicalRegionName": "1",
    "manufacturer": "Sample co., ltd",
    "matchKey": "vbcepketwsgbhfuerjkiziukiigvjsbihonpqksidxhtyxwizokopubwyakmxsdxgazkvyurrqgirkopzixyfteymmiqhosdvvcq",
    "meCategory": "network",
    "meDn": 809698,
    "meName": "meName",
    "meType": "NE10TE",
    "mergeGroupId": 8328975,
    "mergeKey": "",
    "merged": 0,
    "moDn": "OS=1",
    "moc": "NE10TE",
    "moi": "Address=,source809698,protocol=SNMP,port=215,Mediation Node ID=medNode_1",
    "nativeMeDn": "TestFrame nativeMeDn",
    "nativeMoDn": "nativeMoDn",
    "nativeMoName": "nativeMoName",
    "occurDst": 0,
    "occurTime": 0,
    "occurUtc": 1502777173323,
    "originSystem": "IES",
    "originSystemId": "",
    "originSystemName": "Test System",
    "originSystemType": "OSS",
    "ownerUID": "",
    "probableCause": "TestFrameProbableCause",
    "productName": "NE10TE",
    "reasonId": 0,
    "region": "Global",
    "regionId": "4842174067225512822",
    "reportNorth": 0,
    "resGroupId": 1,
    "resPoolId": 1,
    "resPoolName": "1",
    "rootCsn": "",
    "ruleName": "[Remote Notification Rule] WSC001_ Hot Start",
    "serviceAffectedType": 0,
    "severity": 1,
    "shardId": 4842174067225513000,
    "specialAlarmStatus": 0,
    "subCsn": 1,
    "subRootCsn": "",
    "svcGroupId": "",
    "tenant": "tenantName",
    "tenantId": "tenantId",
    "userData": "TestFrame userdata",
    "vdcId": "1",
    "vdcName": "1",
    "version": 29089,
    "workOrderId": "",
    "workOrderSender": "",
    "workOrderStatus": "0",
    "workOrderUtc": 0
  },
  {
    "ackDst": 0,
    "ackUser": "",
    "ackUtc": 0,
    "acked": 0,
    "additionalInformation": "TestFrame Alarm",
    "address": "255858.255858.255858.255858",
    "affectedService": "iEMP",
    "aggrGroupId": "",
    "aggrRootCsn": "",
    "aggrStatus": 0,
    "alarmGroupId": "100000",
    "alarmId": "eqwddadasdada",
    "alarmName": "adsadasda",
    "arriveUtc": 1502777197552,
    "azoneId": 1,
    "azoneName": "1",
    "backedupOnSource": 0,
    "backupStatus": 0,
    "category": 1,
    "changeFlag": 1,
    "changedFields": [],
    "ckSource": 0,
    "clearCategory": 1,
    "clearDst": 0,
    "clearMatchStrategy": 12,
    "clearTime": 0,
    "clearType": 0,
    "clearUser": "",
    "clearUtc": 0,
    "cleared": 0,
    "comment": "",
    "commentUser": "",
    "commentUtc": 0,
    "corrGroupId": "",
    "count": 1,
    "csn": 8328981,
    "dcId": "",
    "dcName": "",
    "deviceTypeId": "100",
    "domain": "RAN-2G",
    "domainSubnetId": "",
    "endUtc": 1502777197413,
    "eventType": 8,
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
    "firstOccurUtc": 1502777197413,
    "identifier": 0,
    "invalidated": 0,
    "latestOccurDst": 0,
    "latestOccurTime": 0,
    "latestOccurUtc": 1502777197413,
    "locParseFlag": 0,
    "logicalRegionId": 1,
    "logicalRegionName": "1",
    "manufacturer": "Sample co., ltd",
    "matchKey": "pellogedohxvkyvivdyduumwkhkehvcihwarpmmctbtnfbapopedbcxsoibqxknjggcpfdjselljeknmbxpqgtghxwurleugbkhz",
    "meCategory": "network",
    "meDn": 255858,
    "meName": "meName",
    "meType": "NE10TE",
    "mergeGroupId": 8328981,
    "mergeKey": "",
    "merged": 0,
    "moDn": "OS=1",
    "moc": "NE10TE",
    "moi": "Location Information Sample",
    "nativeMeDn": "TestFrame nativeMeDn",
    "nativeMoDn": "nativeMoDn",
    "nativeMoName": "nativeMoName",
    "occurDst": 0,
    "occurTime": 0,
    "occurUtc": 1502777197413,
    "originSystem": "IES",
    "originSystemId": null,
    "originSystemName": "Test System",
    "originSystemType": "OSS",
    "ownerUID": "",
    "probableCause": "TestFrameProbableCause",
    "productName": "NE10TE",
    "reasonId": 0,
    "region": "Global",
    "regionId": "5680520315802274992",
    "reportNorth": 0,
    "resGroupId": 1,
    "resPoolId": 1,
    "resPoolName": "1",
    "rootCsn": "",
    "ruleName": "",
    "serviceAffectedType": 0,
    "severity": 1,
    "shardId": 5680520315802275000,
    "specialAlarmStatus": 0,
    "subCsn": 1,
    "subRootCsn": "",
    "svcGroupId": "",
    "tenant": "tenantName",
    "tenantId": "tenantId",
    "userData": "TestFrame userdata",
    "vdcId": "1",
    "vdcName": "1",
    "version": 1437,
    "workOrderId": "",
    "workOrderSender": "",
    "workOrderStatus": "0",
    "workOrderUtc": 0
  }
]
```

## Common Error Codes

No built-in error code data for this service.
