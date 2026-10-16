# CreateAlarmRule

创建一条告警规则。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://ip:port/v1.0/{projectId}/alarms"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/alarms`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_name
    required    string    body    告警名称，只能包含0-9/az/A-Z/_/-或汉字，长度1-128。
  --condition.comparison_operator
    required    string    body    告警阈值的比较条件，可以是>、=、<、>=、<=。
  --condition.count
    required    integer    body    连续发生次数，取值范围[1,5]。
  --condition.filter
    required    string    body    数据聚合的方式，支持max、min、average、sum、variance，分别表示最大值、最小值、平均值、求和值、方差值。
  --condition.period
    required    integer    body    告警条件判断周期，单位为秒，支持的值为1（实时），300，1200，3600，14400，86400。
  --condition.value
    required    string    body    告警阈值。取值范围[0,Number.MAX_VALUE]，Number.MAX_VALUE值为1.7976931348623157e+308
  --metric.dimensions.[N].name
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --metric.dimensions.[N].value
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --metric.metric_name
    required    string    body    指标名称，必须以字母开头，只能包含0-9/a-z/AZ/_，长度最短为1，最大为64。
  --metric.namespace
    required    string    body    指标命名空间，必须以字母开头，只能包含0-9/a-z/AZ/_，总长度最短为3，最大为32。
  --alarm_action_enabled
    optional    boolean    body    是否启用该条告警触发的动作，默认为true。注：若alarm_action_enabled为true，对应的alarm_actions、insufficientdata_actions、ok_actions至少有一个不能为空。
  --alarm_actions.[N].notificationList.[N]
    optional    array<string>    body    被通知人topicUrn列表，列表最长为5，topicUrn可从SMN获取。当前不支持该字段。
  --alarm_actions.[N].type
    optional    string    body    告警动作类型，notification（邮件通知，暂不支持），autoscaling（AS使用），groupwatch（RTS使用）
  --alarm_description
    optional    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --alarm_enabled
    optional    boolean    body    是否启用该条告警，默认为true。
  --alarm_level
    optional    string    body    告警级别，默认为2。
  --alarm_type
    optional    string    body    告警类型。
  --condition.unit
    optional    string    body    数据的单位，长度1-10。
  --insufficientdata_actions.[N].notificationList.[N]
    optional    array<string>    body    被通知人topicUrn列表，列表最长为5，topicUrn可从SMN获取。当前不支持该字段。
  --insufficientdata_actions.[N].type
    optional    string    body    告警动作类型，notification（邮件通知，暂不支持），autoscaling（AS使用），groupwatch（RTS使用）
  --ok_actions.[N].notificationList.[N]
    optional    array<string>    body    被通知人topicUrn列表，列表最长为5，topicUrn可从SMN获取。当前不支持该字段。
  --ok_actions.[N].type
    optional    string    body    告警动作类型，notification（邮件通知，暂不支持），autoscaling（AS使用），groupwatch（RTS使用）
  --regionId
    optional    string    body    区域ID。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateAlarmRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateAlarmRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_action_enabled": true,
    "alarm_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "alarm_description": "value",
    "alarm_enabled": true,
    "alarm_level": "value",
    "alarm_name": "value",
    "alarm_type": "value",
    "condition": {
      "comparison_operator": "value",
      "count": 1,
      "filter": "value",
      "period": 1,
      "unit": "value",
      "value": "value"
    },
    "insufficientdata_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ok_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "regionId": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "alarm_id": "al1450321795427dR8p5mQBo"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
