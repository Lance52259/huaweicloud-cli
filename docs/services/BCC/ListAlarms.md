# ListAlarms

查询告警列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/alarms`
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
  --end_time
    optional    string    query    查询范围结束时间，例如：2025-03-21T09:31:45Z。
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --namespace
    optional    string    query    告警命名空间，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  --region_id
    optional    string    query    RegionID
  --resource_id
    optional    string    query    资源ID
  --start_time
    optional    string    query    查询范围起始时间，例如：2025-03-20T09:31:45Z。
  --status
    optional    string    query    告警状态，取值范围：ok，alarm，invalid。
```

## 请求示例

1. 执行 `hcloud BCC ListAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListAlarms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "alarm_rule_id": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "namespace": "value",
    "region_id": "value",
    "resource_id": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud BCC ListAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    本次分页查询响应的告警数量
  next_marker
    string    下一页的marker
  alarms.[N].alarm_record_id
    string    告警记录ID
  alarms.[N].eps_id
    string    企业项目ID
  alarms.[N].status
    string    告警状态，取值范围：ok,alarm,invalid
  alarms.[N].severity
    string    告警级别,取值范围：1,2,3,4
  alarms.[N].generate_time
    string    告警产生时间
  alarms.[N].last_update_time
    string    最后更新时间
  alarms.[N].duration
    string    持续时长
  alarms.[N].alarm_type
    string    告警类型
  alarms.[N].namespace
    string    告警命名空间，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  alarms.[N].abnormal_resource
    string    异常资源数量
  alarms.[N].alarm_policy
    string    告警策略
  alarms.[N].region_id
    string    RegionID
  alarms.[N].alarm_rule_name
    string    告警规则名称
  alarms.[N].alarm_rule_id
    string    告警规则ID
  alarms.[N].alarm_datapoints
    string    计算出该条告警记录的资源监控数据上报时间和监控数值
  alarms.[N].metric
    string    告警指标
  alarms.[N].condition
    string    告警触发条件
  alarms.[N].alarm_actions
    string    告警触发的动作
  alarms.[N].ok_actions
    string    告警恢复触发的动作
  alarms.[N].additional_info
    string    告警记录额外字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarms": [
    {
      "abnormal_resource": "[{\"name\":\"resource_id\",\"value\":\"f943ef69-1071-4a46-9c45-962c7f826da5\",\"resource_name\":\"\",\"ep_id\":\"\"}]",
      "additional_info": "{\"resource_id\":\"f943ef69-1071-4a46-9c45-962c7f826da5\",\"resource_name\":\"vault-bcc-01\",\"event_id\":\"ev1746577941317md5OORL7o\"}",
      "alarm_actions": "[]",
      "alarm_datapoints": "[{\"time\":\"2025-05-07T08:32:21+08:00\",\"value\":1.0}]",
      "alarm_policy": "{\"period\":\"0\",\"filter\":\"average\",\"comparison_operator\":\"\u003e=\",\"value\":1.0,\"unit\":\"count\",\"count\":1,\"suppress_duration\":null}",
      "alarm_record_id": "ah1746577942094DeKqqmW8J",
      "alarm_rule_id": "al1744938349038MxeekzOjp",
      "alarm_rule_name": "alarm-3gdt-test",
      "alarm_type": "EVENT.SYS",
      "condition": null,
      "duration": "1554591000",
      "eps_id": "",
      "generate_time": "2025-04-19T00:42:30Z",
      "last_update_time": "2025-05-07T00:32:21Z",
      "metric": null,
      "namespace": "SYS.CBR",
      "ok_actions": "[]",
      "region_id": "region-xx-7",
      "severity": "2",
      "status": "alarm"
    }
  ],
  "count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
