# ListCurrentAlarms

查询应用下的告警列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/current-alarms`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --condition
    optional    string    query    查询过滤条件，格式为经过URL编码的键值对JSON字符串。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListCurrentAlarms --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarms": [
    {
      "ackDst": 0,
      "ackUser": "",
      "ackUtc": 0,
      "acked": 0,
      "additionalInformation": "产生条件≥3%, 发生时采集值=3.10872%, 发生时刻=2020-04-26 21:31:00",
      "address": "127.0.0.1",
      "affectedService": "",
      "aggrGroupId": "",
      "aggrRootCsn": "",
      "aggrStatus": 0,
      "alarmGroupId": "100000",
      "alarmId": "0002000200010001",
      "alarmName": "【自定义监控】CPU使用率超过阈值",
      "arriveUtc": 1587907871373,
      "azoneId": "",
      "azoneName": "",
      "backedupOnSource": 0,
      "backupStatus": 0,
      "category": 1,
      "changeFlag": 1,
      "changedFields": [],
      "ckSource": 0,
      "clearCategory": 1,
      "clearDst": 0,
      "clearMatchStrategy": 0,
      "clearTime": 0,
      "clearType": 0,
      "clearUser": "",
      "clearUtc": 0,
      "cleared": 0,
      "comment": "",
      "commentUser": "",
      "commentUtc": 0,
      "corrGroupId": "\u0026236585\u0026",
      "count": 1,
      "csn": 236585,
      "dcId": "",
      "dcName": "",
      "deviceTypeId": "",
      "domain": "",
      "domainSubnetId": "",
      "endUtc": 1587907871,
      "eventType": 4,
      "extParams": {},
      "firstOccurDst": 0,
      "firstOccurTime": 1587936660000,
      "firstOccurUtc": 1587907860000,
      "identifier": 0,
      "invalidated": 0,
      "latestOccurDst": 0,
      "latestOccurTime": 1587936660000,
      "latestOccurUtc": 1587907860000,
      "locParseFlag": 0,
      "logicalRegionId": "02F3823319A13887B536D798285B7B82",
      "logicalRegionName": "华北",
      "manufacturer": "",
      "matchKey": "OSS_3B3BCB9AA9113E84840459142DF68C3D_562958543421441_1",
      "meCategory": "CLOUD_VM",
      "meDn": "3B3BCB9AA9113E84840459142DF68C3D",
      "meName": "ecs-chenyanjia-0414-0001",
      "meType": "CLOUD_VM",
      "mergeGroupId": 236585,
      "mergeKey": "I+DuLM9diyISukRgaNpCcw",
      "merged": 1,
      "merged_alarms": [],
      "moDn": "",
      "moc": "弹性云服务器",
      "moi": "宿主机=1CAA3F0B-18F8-E611-B9BC-707990A21420, 名称=ecs-chenyanjia-0414-0001, ID=24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMeDn": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMoDn": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "nativeMoName": "",
      "occurDst": 0,
      "occurTime": 1587936660000,
      "occurUtc": 1587907860000,
      "originSystem": "OSS",
      "originSystemId": "0",
      "originSystemName": "OSS",
      "originSystemType": "OSS",
      "ownerUID": "",
      "probableCause": "",
      "productName": "",
      "reasonId": 0,
      "region": "Global",
      "regionId": "C4CA4238A0B933828DCC509A6F75849B",
      "reportNorth": 0,
      "resGroupId": "",
      "resPoolId": "",
      "resPoolName": "",
      "rootCsn": "",
      "ruleName": "",
      "serviceAffectedType": 0,
      "severity": 1,
      "shardId": 118,
      "specialAlarmStatus": 0,
      "subCsn": 0,
      "subRootCsn": "",
      "svcGroupId": "",
      "tenant": "",
      "tenantId": "",
      "userData": "",
      "vdcId": "c553789d-58f6-40dd-8f5d-81182a321c76",
      "vdcName": "APPVDC",
      "version": 57,
      "workOrderId": "",
      "workOrderSender": "",
      "workOrderStatus": "0",
      "workOrderUtc": 0
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
