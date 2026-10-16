# UpdateReport

更新报告

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    报告ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --binding_wizard
    required    string    body    报告页面内容
  --report_name
    required    string    body    报告名称
  --cc
    optional    string    body    抄送人
  --content
    optional    string    body    邮件内容
  --frequency
    optional    string    body    报告发送频率，daily，monthly，weekly
  --language
    optional    string    body    语言
  --layout_id
    optional    string    body    布局id
  --notification_task
    optional    string    body    通知任务id
  --report_file_type
    optional    string    body    报告类型，支持图片、pdf、html
  --report_id
    optional    string    body    报告Id
  --report_period
    optional    string    body    报告周期 weekly, daily, annual, monthly
  --report_range.end
    optional    string    body    终止时间
  --report_range.start
    optional    string    body    起始时间
  --report_rule_infos.[N].end_time.day
    optional    integer    body    报告统计周期的日期，前一天为-1，当天为0
  --report_rule_infos.[N].end_time.month
    optional    integer    body    报告统计周期的日期，上一月为-1，本月为0
  --report_rule_infos.[N].end_time.time
    optional    string    body    报告统计周期的结束，具体时间，时分秒格式
  --report_rule_infos.[N].end_time.week
    optional    integer    body    报告统计周期的日期，前一周为-1，本周为0
  --report_rule_infos.[N].rule
    optional    string    body    报告发送任务cron表达式
  --report_rule_infos.[N].rule_end
    optional    string    body    报告发送任务启动截止时间
  --report_rule_infos.[N].start_time.day
    optional    integer    body    报告统计周期的日期，前一天为-1，当天为0
  --report_rule_infos.[N].start_time.month
    optional    integer    body    报告统计周期的日期，上一月为-1，本月为0
  --report_rule_infos.[N].start_time.time
    optional    string    body    报告统计周期的开始，具体时间，时分秒格式
  --report_rule_infos.[N].start_time.week
    optional    integer    body    报告统计周期的日期，前一周为-1，本周为0
  --status
    optional    string    body    报告状态 enable, disable
  --subject
    optional    string    body    备注
  --timezone
    optional    string    body    信息
  --title
    optional    string    body    邮件标题
  --to
    optional    string    body    收件人
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateReport/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateReport/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "binding_wizard": "value",
    "cc": "value",
    "content": "value",
    "frequency": "value",
    "language": "value",
    "layout_id": "value",
    "notification_task": "value",
    "report_file_type": "value",
    "report_id": "value",
    "report_name": "value",
    "report_period": "value",
    "report_range": {
      "end": "value",
      "start": "value"
    },
    "report_rule_infos": [
      {
        "end_time": {
          "day": 1,
          "month": 1,
          "time": "value",
          "week": 1
        },
        "rule": "value",
        "rule_end": "value",
        "start_time": {
          "day": 1,
          "month": 1,
          "time": "value",
          "week": 1
        }
      }
    ],
    "status": "value",
    "subject": "value",
    "timezone": "value",
    "title": "value",
    "to": "value"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateReport/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    响应示例
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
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
