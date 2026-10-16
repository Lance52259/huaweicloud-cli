# ShowHisAlarmsByCsns

历史/当前告警查询，根据告警流水号获取告警信息。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|1tps|
|吞吐量（small）|1tps|
|吞吐量（medium）|1tps|
|吞吐量（large）|1tps|
|TP50请求时延|5000ms|
|TP99.9请求时延|15000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/fault/v1/history-alarms`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --csns.[N]
    required    array<integer>    query    被查告警的流水号，建议数量不超过200个。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowHisAlarmsByCsns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowHisAlarmsByCsns --skeleton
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
hcloud ManageOneOCHCS ShowHisAlarmsByCsns --cli-profile=profileName --cli-jsonInput=request.json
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

## 常见错误码

该云服务暂无内置错误码数据。
