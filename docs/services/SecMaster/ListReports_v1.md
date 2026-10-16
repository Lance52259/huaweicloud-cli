# ListReports

获取报告列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --report_period
    required    string    query    报告周期
  --status
    required    string    query    状态
```

## 请求示例

```bash
hcloud SecMaster ListReports/v1 --cli-profile=profileName --project_id=value --workspace_id=value --report_period=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    报告id
  [N].report_name
    string    报告名称
  [N].report_period
    string    报告周期 weekly, daily, annual, monthly
  [N].report_range.start
    string    起始时间
  [N].report_range.end
    string    终止时间
  [N].language
    string    语言
  [N].notification_task
    string    通知任务id
  [N].layout_id
    string    布局id
  [N].status
    string    报告状态 enable, disable
  [N].is_generated
    boolean    报告是否已生成
  [N].report_rule_infos.[N].id
    string    报告发送规则id
  [N].report_rule_infos.[N].project_id
    string    租户ID
  [N].report_rule_infos.[N].workspace_id
    string    工作空间ID
  [N].report_rule_infos.[N].cycle
    string    数据周期
  [N].report_rule_infos.[N].rule
    string    cron表达式
  [N].report_rule_infos.[N].start_time
    string    报告数据周期开始时间
  [N].report_rule_infos.[N].end_time
    string    报告数据周期结束时间
  [N].report_rule_infos.[N].email_title
    string    邮件标题
  [N].report_rule_infos.[N].email_to
    string    收件人邮箱
  [N].report_rule_infos.[N].email_content
    string    邮件内容
  [N].report_rule_infos.[N].report_file_type
    string    报告类型，支持图片、pdf、html
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "language": "zh-cn",
    "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "notification_task": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "report_name": "test",
    "report_period": "daily",
    "report_rule_infos": [],
    "status": "enable"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
