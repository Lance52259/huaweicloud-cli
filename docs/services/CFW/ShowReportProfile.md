# ShowReportProfile

获取安全报告模板

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/report-profile/{{report_profile_id}}`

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
```

## 请求示例

```bash
hcloud CFW ShowReportProfile --cli-profile=profileName --project_id=value --report_profile_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.category
    string    **参数解释**：
    报告类型
    **取值范围**：
    daily 日报
    weekly 周报
    custom 自定义报告
  data.description
    string    **参数解释**：
    描述信息
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    模板名称
    **取值范围**：
    不涉及
  data.send_period
    integer    **参数解释**：
    发送时间
    **取值范围**：
    不涉及
  data.send_week_day
    integer    **参数解释**：
    发送星期
    **取值范围**：
    不涉及
  data.statistic_period.end_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  data.statistic_period.start_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  data.status
    integer    **参数解释**：
    启用状态
    **取值范围**：
     0 关闭 1 启用
  data.topic_name
    string    **参数解释**：
    通知主题名称
    **取值范围**：
     不涉及
  data.topic_urn
    string    **参数解释**：
    通知主题urn
    **取值范围**：
     不涉及
  data.subscription_type
    integer    **参数解释**：
    通知方式
    **取值范围**：
    0 SMN通知方式 1 不需要通知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "category": "daily",
    "name": "test",
    "send_period": 16,
    "status": 1,
    "topic_name": "test",
    "topic_urn": "urn:smn:cn-north-4:eb7accd78ea845078275b2ad5280a109:test"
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
