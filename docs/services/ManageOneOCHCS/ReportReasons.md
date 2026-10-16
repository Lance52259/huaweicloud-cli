# ReportReasons

上报告警可能原因与修复建议信息。如果记录不存在就增加，已存在就更新。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|150ms|
|TP99.9请求时延|2000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/fault/v1/alarm-reasons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N].alarmId
    required    string    body    告警标识。来自driver的告警唯一标识，driver内唯一。
  --[N].operationType
    required    integer    body    操作类型。（预留字段）
  --[N].alarmGroupId
    optional    string    body    告警分组标识。各领域使用的分组标识，应遵循SingleEMS集成规范。（注意：出于兼容性考虑，如果上报者没有填写，告警服务使用originSystemType补填，即两者选填其一）
  --[N].causes
    optional    string    body    告警原因。如未填写，则默认值为空。(注意：causes与repairAction二者选填其一，或者都填)
  --[N].defineField
    optional    integer    body    字段定义。
  --[N].description
    optional    string    body    告警含义。
  --[N].expFormat
    optional    string    body    特殊字段的拼接格式。
  --[N].originSystemType
    optional    string    body    来源系统类型（特殊：对接的是设备而不是系统时，该字段对应设备类型标识, 与alarmGroupId, 两者选填其一）。
  --[N].reasonId
    optional    integer    body    告警原因标识。该字段表示导致本告警产生的具体原因的说明。一条告警可能有多个产生原因，该字段用于标识本条告警的具体原因。该具体原因的原因描述和修复建议，保存在静态信息的帮助信息表中。如未填写，则默认值为0。
  --[N].repairAction
    optional    string    body    告警修复建议。如未填写，则默认值为空。(注意：causes与repairAction二者选填其一，或者都填)
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ReportReasons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportReasons --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ReportReasons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
