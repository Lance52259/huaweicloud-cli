# UpdateReportProfile

更新安全报告模板

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/report-profile/{{report_profile_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_profile_id
    required    string    path    **参数解释**：
    安全报告模板ID，可以通过调用[查询安全报告模板列表接口]获得，通过返回值中的data.records.profile_id获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    模板描述
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    body    **参数解释**：
    模板名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --send_period
    optional    integer    body    **参数解释**：
    发送时间，日报和周报需要设置
    **约束限制**：
    不涉及
    **取值范围**：
    0-23
    **默认取值**：
    不涉及
  --send_week_day
    optional    integer    body    **参数解释**：
    发送星期，周报需要设置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --statistic_period.end_time
    optional    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --statistic_period.start_time
    optional    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --status
    optional    integer    body    **参数解释**：
    启用状态
    **约束限制**：
    不涉及
    **取值范围**：
    0 关闭
    1 启用
    **默认取值**：
    不涉及
  --subscription_type
    optional    integer    body    **参数解释**：
    通知方式
    **约束限制**：
    不涉及
    **取值范围**：
    0 SMN通知方式
    1 不需要通知
    **默认取值**：
    不涉及
  --topic_urn
    optional    string    body    **参数解释**：
    通知群组
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW UpdateReportProfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateReportProfile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "send_period": 1,
    "send_week_day": 1,
    "statistic_period": {
      "end_time": 1,
      "start_time": 1
    },
    "status": 1,
    "subscription_type": 1,
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value",
    "report_profile_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW UpdateReportProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    模板ID
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    模板名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "de068699-a2d6-4f3d-8e14-c0ac16ff364e",
    "name": "test"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
