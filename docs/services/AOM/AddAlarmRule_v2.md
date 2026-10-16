# AddAlarmRule

该接口用于添加一条阈值规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/alarm-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_level
    required    integer    body    告警级别。1：紧急，2：重要，3：一般，4：提示。
  --alarm_rule_name
    required    string    body    阈值规则名称。规则名称包含大小写字母、数字、特殊字符（-_）和汉字组成，不能以特殊字符开头或结尾，最大长度为100。
  --comparison_operator
    required    string    body    超限条件。<：小于阈值。>：大于阈值。<=：小于等于阈值。>=：大于等于阈值。
  --dimensions.[N].name
    required    string    body    维度名称。
  --dimensions.[N].value
    required    string    body    维度取值。
  --evaluation_periods
    required    integer    body    间隔周期。
  --metric_name
    required    string    body    时间序列名称。名称长度取值范围为1~255个字符。
  --namespace
    required    string    body    时间序列命名空间。
  --period
    required    integer    body    统计周期。60000：一分钟。300000：五分钟。900000：十五分钟。3600000：一小时。
  --statistic
    required    string    body    统计方式。
  --threshold
    required    string    body    超限值。
  --unit
    required    string    body    时间序列单位
  --action_enabled
    optional    boolean    body    是否启用通知。
  --alarm_actions.[N]
    optional    array<string>    body    告警状态通知列表。
  --alarm_advice
    optional    string    body    告警清除建议。
  --alarm_description
    optional    string    body    阈值规则描述。
  --insufficient_data_actions.[N]
    optional    array<string>    body    数据不足通知列表。
  --is_turn_on
    optional    boolean    body    阈值规则是否启用。
  --ok_actions.[N]
    optional    array<string>    body    正常状态通知列表。
```

## 请求示例

1. 执行 `hcloud AOM AddAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM AddAlarmRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_enabled": true,
    "alarm_actions": [
      {}
    ],
    "alarm_advice": "value",
    "alarm_description": "value",
    "alarm_level": 1,
    "alarm_rule_name": "value",
    "comparison_operator": "value",
    "dimensions": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "evaluation_periods": 1,
    "insufficient_data_actions": [
      {}
    ],
    "is_turn_on": true,
    "metric_name": "value",
    "namespace": "value",
    "ok_actions": [
      {}
    ],
    "period": 1,
    "statistic": "value",
    "threshold": "value",
    "unit": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM AddAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_rule_id
    integer    阈值规则id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_rule_id": 1134050083814244400
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02001102",
  "error_msg": "this Threshold rule name has been existed",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.02001500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
