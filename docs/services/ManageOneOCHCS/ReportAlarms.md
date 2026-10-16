# ReportAlarms

上报告警或事件。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.99%|
|可用性|Tier4|
|数据一致性|强一致|
|吞吐量（tiny2）|10tps|
|吞吐量（small）|10tps|
|吞吐量（medium）|10tps|
|吞吐量（large）|10tps|
|TP50请求时延|150ms|
|TP99.9请求时延|1000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/fault/v1/alarms`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ReportAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportAlarms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ReportAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
