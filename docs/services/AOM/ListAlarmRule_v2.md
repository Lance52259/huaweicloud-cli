# ListAlarmRule

该接口用于查询阈值规则列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于限制结果数据条数。
    取值范围(0,1000]，默认值为1000。
  --offset
    optional    string    query    分页信息。
```

## 请求示例

```bash
hcloud AOM ListAlarmRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_data.count
    integer    当前返回结果条数。
  meta_data.start
    string    下一个开始的标记，用于分页，null表示无更多数据。
  meta_data.total
    integer    总条数。
  thresholds.[N].action_enabled
    boolean    是否启用通知。
  thresholds.[N].alarm_actions.[N]
    array<string>    告警状态通知列表。
  thresholds.[N].alarm_advice
    string    告警清除建议。
  thresholds.[N].alarm_description
    string    阈值规则描述。
  thresholds.[N].alarm_level
    string    告警级别。
  thresholds.[N].alarm_rule_id
    string    阈值规则ID。
  thresholds.[N].alarm_rule_name
    string    阈值规则名称。
  thresholds.[N].comparison_operator
    string    极限条件。
  thresholds.[N].dimensions.[N].name
    string    维度名称。
  thresholds.[N].dimensions.[N].value
    string    维度取值。
  thresholds.[N].evaluation_periods
    integer    间隔周期。
  thresholds.[N].id_turn_on
    boolean    阈值规则是否启用。
  thresholds.[N].insufficient_data_actions.[N]
    array<string>    数据不足通知列表。
  thresholds.[N].metric_name
    string    时间序列名称。
  thresholds.[N].namespace
    string    时间序列命名空间。
  thresholds.[N].ok_actions.[N]
    array<string>    正常状态通知列表。
  thresholds.[N].period
    integer    统计周期。
  thresholds.[N].policy_name
    string    阈值规则模板名称。
  thresholds.[N].resources.[N]
    array<string>    资源信息(已废弃)。
  thresholds.[N].state_reason
    string    原因描述。
  thresholds.[N].state_updated_timestamp
    string    状态更新时间戳。
  thresholds.[N].state_value
    string    服务状态。
  thresholds.[N].statistic
    string    统计方式。
  thresholds.[N].threshold
    string    临界值。
  thresholds.[N].type
    string    阈值规则类型。
  thresholds.[N].unit
    string    阈值单元。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_data": [
    {
      "count": 10,
      "total": 100
    }
  ],
  "thresholds": [
    {
      "action_enabled": false,
      "alarm_actions": null,
      "alarm_advice": null,
      "alarm_description": null,
      "alarm_level": 3,
      "alarm_rule_id": 2137,
      "alarm_rule_name": "aom_rule",
      "comparison_operator": "\u003e=",
      "dimensions": [
        {
          "name": "appName"
        },
        {
          "value": "rhm-broker"
        }
      ],
      "evaluation_periods": 1,
      "id_turn_on": true,
      "insufficient_data_actions": null,
      "metric_name": "cpuCoreLimit",
      "namespace": "PAAS.CONTAINER",
      "ok_actions": null,
      "period": 60000,
      "policy_name": "23,",
      "resources": [],
      "state_reason": null,
      "state_updated_timestamp": null,
      "state_value": "alarm",
      "statistic": "average",
      "threshold": 0,
      "type": "single,",
      "unit": "Core"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02003SVCSTG_AMS_4000123",
  "error_msg": "The rule does not exist",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
