# ShowActiveAlarmsByCsns

当前告警查询，根据告警流水号获取告警信息。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.95%|
|可用性|Tier3|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|3tps|
|吞吐量（small）|3tps|
|吞吐量（medium）|3tps|
|吞吐量（large）|3tps|
|TP50请求时延|500ms|
|TP99.9请求时延|2000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/fault/v1/current-alarms`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --csns.[N]
    optional    array<integer>    query    被查告警的流水号，建议数量不超过200个，缺省值查询告警为空。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "csns.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS ShowActiveAlarmsByCsns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
