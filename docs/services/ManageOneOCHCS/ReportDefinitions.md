# ReportDefinitions

上报告警定义信息。如果记录不存在就增加，已存在就更新。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.90%|
|可用性|Tier2|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|150ms|
|TP99.9请求时延|1000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/fault/v1/alarm-definitions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N].alarmGroupId
    optional    string    body    告警分组标识。各领域使用的分组标识，应遵循SingleEMS集成规范。（注意：该字段为必填，出于兼容性考虑，如果上报者没有填写，告警服务使用originSystemType补填。）
  --[N].alarmGroupName
    optional    string    body    告警分组名称。如未填写，则使用alarmGroupId替代。
  --[N].alarmId
    optional    string    body    告警标识。来自Driver的告警唯一标识，driver内唯一。
  --[N].alarmName
    optional    string    body    告警名称。（注意：该字段为必填，出于兼容性考虑，如果上报者没有填写，告警服务使用alarmId补填。）
  --[N].category
    optional    integer    body    告警or事件：
    * 1-告警
    * 2-事件
  --[N].clearCategory
    optional    integer    body    告警清除类别：
    * 0 默认值
    * 1 自动清除
    * 2 手动清除
  --[N].clearStrategy
    optional    integer    body    告警清除策略。
  --[N].description
    optional    string    body    告警描述。
  --[N].domainType
    optional    integer    body    告警领域。
  --[N].eventType
    optional    integer    body    事件类型。
  --[N].originSystemType
    optional    string    body    来源系统类型（特殊：对接设备而不是系统时，对应于设备类型标识）。
  --[N].reasonType
    optional    integer    body    原因类型。
  --[N].relativeAlmId
    optional    integer    body    相关性告警id。
  --[N].service
    optional    string    body    静态信息归属服务。
  --[N].severity
    optional    integer    body    告警级别：
    * 1-紧急
    * 2-重要
    * 3-次要
    * 4-提示
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ReportDefinitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportDefinitions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ReportDefinitions --cli-profile=profileName --cli-jsonInput=request.json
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
