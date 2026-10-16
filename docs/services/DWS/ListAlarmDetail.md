# ListAlarmDetail

查询告警详情列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    optional    integer    query    **参数解释**：
    开始UTC时间，单位精确到毫秒。
    **取值范围**：
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10。
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --recent_day
    optional    integer    query    **参数解释**：
    查询前N天到当前时间范围内的告警。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
  --time_zone
    optional    string    query    **参数解释**：
    时区信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    GMT+08:00
  --to
    optional    integer    query    **参数解释**：
    结束UTC时间，单位精确到毫秒。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListAlarmDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListAlarmDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "limit": "value",
    "offset": "value",
    "recent_day": 1,
    "time_zone": "value",
    "to": 1
  }
}
```

```bash
hcloud DWS ListAlarmDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    告警详情总数。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_id
    string    **参数解释**：
    告警定义ID。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_name
    string    **参数解释**：
    告警名称。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_level
    string    **参数解释**：
    告警级别。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_source
    string    **参数解释**：
    告警服务。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_message
    string    **参数解释**：
    告警消息。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_location
    string    **参数解释**：
    告警定位信息。
    **取值范围**：
    不涉及。
  alarm_details.[N].resource_id
    string    **参数解释**：
    告警源ID。
    **取值范围**：
    不涉及。
  alarm_details.[N].resource_id_name
    string    **参数解释**：
    告警源名称。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_generate_date
    string    **参数解释**：
    告警日期。
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_status
    string    **参数解释**：
    告警状态。
    **取值范围**：
    - 0：未恢复。
    - 1：已恢复。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_details": [
    {
      "alarm_generate_date": "2022-10-27 08:11:29",
      "alarm_id": "DWS_01010",
      "alarm_level": "1",
      "alarm_location": "cluster_id: 5e76e8e2-d0cf-4b64-9d9a-aadbb04b54f7,cluster_name: evs-09,集群类型: dws,domain_name: ,domain_id: 0676610f3a0a4c2c80c50bea7ddf18c1,",
      "alarm_message": "CloudService=DWS, resourceId: 5e76e8e2-d0cf-4b64-9d9a-aadbb04b54f7, resourceIdName: evs-09, domain_name=, domain_id=0676610f3a0a4c2c80c50bea7ddf18c1, res_domain_name=op_svc_dws_0676610f3a0a4c2c80c50bea7ddf18c1",
      "alarm_name": "集群状态异常",
      "alarm_source": "DWS",
      "alarm_status": "0",
      "resource_id": "5e76e8e2-d0cf-4b64-9d9a-aadbb04b54f7",
      "resource_id_name": "evs-09"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
