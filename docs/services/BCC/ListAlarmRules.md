# ListAlarmRules

查询告警规则列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/alarm-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --alarm_rule_id
    optional    string    query    告警规则ID
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为100，用于限制结果数据条数。
  --namespace
    optional    string    query    告警命名空间，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  --offset
    optional    integer    query    分页起始值，默认值为0。
  --region_id
    optional    string    query    RegionID
```

## 请求示例

1. 执行 `hcloud BCC ListAlarmRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListAlarmRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "alarm_rule_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "region_id": "value"
  }
}
```

```bash
hcloud BCC ListAlarmRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    告警规则总条数
  alarm_rules.[N].alarm_id
    string    告警规则ID
  alarm_rules.[N].name
    string    告警名称
  alarm_rules.[N].description
    string    告警描述
  alarm_rules.[N].namespace
    string    告警命名空间，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  alarm_rules.[N].policies
    string    告警策略
  alarm_rules.[N].resources
    string    资源列表
  alarm_rules.[N].type
    string    告警类型
  alarm_rules.[N].enabled
    boolean    告警开关
  alarm_rules.[N].notification_enabled
    boolean    是否开启告警通知
  alarm_rules.[N].alarm_notifications
    string    告警触发的动作
  alarm_rules.[N].ok_notifications
    string    告警恢复触发的动作
  alarm_rules.[N].notification_begin_time
    string    告警通知开启时间
  alarm_rules.[N].notification_end_time
    string    告警通知关闭时间
  alarm_rules.[N].region_id
    string    RegionID
  alarm_rules.[N].enterprise_project_id
    string    企业项目ID
  alarm_rules.[N].alarm_template_id
    string    告警规则关联告警模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_rules": [
    {
      "alarm_id": "al1648354591415NnDDdewNe",
      "alarm_notifications": "[{\"type\":\"notification\",\"notification_list\":[\"urn:smn:region-xx-7:f3329ef1d6bc4ce9acbcef0c510de736:MapDS-Manager\"]}]",
      "alarm_template_id": null,
      "description": "",
      "enabled": true,
      "enterprise_project_id": "0",
      "name": "alarm-ch9j",
      "namespace": "SYS.RDS",
      "notification_begin_time": "00:00",
      "notification_enabled": true,
      "notification_end_time": "23:59",
      "ok_notifications": "[]",
      "policies": "[{\"metric_name\":\"PrimaryStandbySwitched\",\"period\":0,\"filter\":\"average\",\"comparison_operator\":\"\u003e=\",\"value\":1.0,\"unit\":\"count\",\"count\":1,\"suppress_duration\":null,\"level\":2}]",
      "region_id": "region-xx-7",
      "resources": "[{\"resource_group_id\":null,\"resource_group_name\":null,\"dimensions\":[]}]",
      "type": "EVENT.SYS"
    }
  ],
  "count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
