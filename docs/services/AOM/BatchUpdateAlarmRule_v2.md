# BatchUpdateAlarmRule

该接口用于批量启停Prometheus监控告警规则、批量修改Prometheus监控告警规则的告警行动规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v4/{{project_id}}/alarm-rules/batch-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml) 。
    - 批量启停或批量修改单个企业项目下实例，填写企业项目id。 
    - 不填 则批量启停或批量修改默认企业项目下实例，默认企业项目id为0。
  --action
    required    string    query    批量操作action：
    
    - enable：批量启动Prometheus监控告警规则
    - disable：批量停止Prometheus监控告警规则
    - BATCH_UPDATE_ACTION_RULE：批量修改Prometheus监控告警规则的告警行动规则
  --alarm_rules.[N].alarm_rule_enable
    optional    boolean    body    当前状态是否启用。
  --alarm_rules.[N].alarm_rule_id
    optional    integer    body    告警规则id。
  --alarm_rules.[N].alarm_rule_name
    optional    string    body    告警规则名称。
  --alarm_rules.[N].alarm_rule_type
    optional    string    body    告警规则类型。
    - metric：Prometheus指标
    - event： 事件
  --alarm_rules.[N].enterprise_project_id
    optional    string    body    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml) 。 
    批量启停或批量修改单个企业项目下实例，填写企业项目id。
  --update_action_rules.[N].alarm_rule_id
    optional    integer    body    告警规则id。
  --update_action_rules.[N].alarm_rule_name
    optional    string    body    告警规则名称。
  --update_action_rules.[N].alarm_rule_type
    optional    string    body    告警规则类型。
  --update_action_rules.[N].bind_notification_rule_id
    optional    string    body    待绑定的告警行动规则名称。
  --update_action_rules.[N].frequency
    optional    string    body    通知频率
    - 当通知类型为“alarm_policy”时，填“-1”
    - 当通知类型为“direct”时，
       - “0”：只告警一次
       - “300”：每5分钟
       - “600”：每10分钟
       - “900”：每15分钟
       - “1800”：每30分钟
       - “3600”：每1小时
       - “10800”：每3小时
       - “21600”：每6小时
       - “43200”：每12小时
       - “86400”：每天
  --update_action_rules.[N].notification_enable
    optional    boolean    body    是否启用告警通知规则。
    - 当通知类型为“direct”时，填true
    - 当通知类型为“alarm_policy”时，填false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则notification_enable需设置为false。
  --update_action_rules.[N].notification_type
    optional    string    body    通知类型。
    - “direct”：直接告警
    - “alarm_policy”：告警降噪
  --update_action_rules.[N].notify_resolved
    optional    boolean    body    告警解决是否通知。
    - true：通知
    - false：不通知
  --update_action_rules.[N].notify_triggered
    optional    boolean    body    告警触发是否通知。
    - true：通知
    - false：不通知
  --update_action_rules.[N].route_group_enable
    optional    boolean    body    启用告警分组规则。
    - 当通知类型为“alarm_policy”时：true
    - 当通知类型为“direct”时：false
    如果告警触发“notify_triggered”或告警恢复“notify_resolved”都设置为false（即都不进行告警通知），则route_group_enable需设置为false。
  --update_action_rules.[N].route_group_rule
    optional    string    body    告警分组规则名称。
    - 当route_group_enable 为true时，填告警分组规则名称
    - 当route_group_enable 为false时，填“”
  --update_type
    optional    string    body    更新类型：BATCH_UPDATE_ACTION_RULE。批量修改告警行动规则时，该参数必填。
```

## 请求示例

1. 执行 `hcloud AOM BatchUpdateAlarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM BatchUpdateAlarmRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_rules": [
      {
        "alarm_rule_enable": true,
        "alarm_rule_id": 1,
        "alarm_rule_name": "value",
        "alarm_rule_type": "value",
        "enterprise_project_id": "value"
      }
    ],
    "update_action_rules": [
      {
        "alarm_rule_id": 1,
        "alarm_rule_name": "value",
        "alarm_rule_type": "value",
        "bind_notification_rule_id": "value",
        "frequency": "value",
        "notification_enable": true,
        "notification_type": "value",
        "notify_resolved": true,
        "notify_triggered": true,
        "route_group_enable": true,
        "route_group_rule": "value"
      }
    ],
    "update_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud AOM BatchUpdateAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_message
    string    错误信息。
  resources.[N].resource_alias
    string    资源名称别名。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].ret_status
    string    资源更新状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "200",
  "error_message": "success",
  "resources": [
    {
      "resource_alias": "0002",
      "resource_name": "0002",
      "ret_status": "Success"
    },
    {
      "resource_alias": "0003",
      "resource_name": "0003",
      "ret_status": "Success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02025026",
  "error_msg": "Input alarmParams  is invalid: rule name or type is empty",
  "error_type": "BAD_REQUEST",
  "trace_id": "ff96d66927d839a49fb93d7ccaab3dae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
