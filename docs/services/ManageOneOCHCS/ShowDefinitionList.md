# ShowDefinitionList

查询告警的定义信息列表。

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
|TP99.9请求时延|1000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/fault/v1/alarm-definitions/list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarmGroupIds.[N]
    optional    array<string>    body    告警分组标识数组。各领域使用的分组标识，应遵循SingleEMS集成规范。（注意：该字段为必填，出于兼容性考虑，如果上报者没有填写，告警服务使用originSystemType补填。）
  --category
    optional    integer    body    告警or事件：
    * 0-所有
    * 1-告警
    * 2-事件（注意：字段允许为空，当级别条件为空时查询满足其他条件的所有类型的告警定义）
  --clearCategory
    optional    integer    body    告警清除方式ADMC/ADAC。
  --eventTypes.[N]
    optional    array<integer>    body    事件类型条件数组。（注意：字段允许为空，当级别条件为空时查询满足其他条件的所有事件类型的告警定义）
  --keys.[N].alarmGroupId
    optional    string    body    告警分组标识。各领域使用的分组标识，应遵循SingleEMS集成规范。（注意：该字段为必填，出于兼容性考虑，如果上报者没有填写，告警服务使用originSystemType补填。）
  --keys.[N].alarmId
    optional    string    body    告警标识。(该字段业务上为必填。)
  --keys.[N].originSystemType
    optional    string    body    来源系统类型。(alarmGroupIds未设置时使用originSystemTypes作为alarmGroupIds条件)
  --limit
    optional    integer    body    查询数据页大小。（注意：limit默认为0）
  --offset
    optional    integer    body    查询起始记录位置，从0开始。（注意：offset默认为0）
  --originSystemTypes.[N]
    optional    array<string>    body    来源系统类型数组。(当alarmGroupIds未设置时使用originSystemTypes作为alarmGroupIds条件)
  --searchKey
    optional    string    body    告警名称模糊搜索关键字。 （注意：字段允许为空，当级别条件为空时查询满足其他条件的所有的告警定义）
  --severities.[N]
    optional    array<integer>    body    告警级别条件数组：
    * 1-紧急
    * 2-重要
    * 3-次要
    * 4-提示（注意：字段允许为空，当级别条件为空时查询满足其他条件的所有级别的告警定义）
  --sortedFieldList.[N].order
    optional    integer    body    排序顺序，0为升序，1为降序。
  --sortedFieldList.[N].sortedField
    optional    string    body    排序字段，如alarmId、alarmName、alarmGroupName、category。
  --useRedefinedName
    optional    boolean    body    是否使用重定义名称。（注意：useRedefinedName默认为false）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowDefinitionList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowDefinitionList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ShowDefinitionList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
