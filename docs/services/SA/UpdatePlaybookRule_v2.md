# UpdatePlaybookRule

Update rule.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    path    rule_id
  --version_id
    required    string    path    version Id value
  --workspace_id
    required    string    path    ID of workspace
  --rule.conditions.[N].data.[N]
    optional    array<string>    body    Detail of the condition.
  --rule.conditions.[N].detail
    optional    string    body    Detail of the condition.
  --rule.conditions.[N].name
    optional    string    body    Name of the condition.
  --rule.cron
    optional    string    body    Cron 表达式
  --rule.expression_type
    optional    string    body    expression type, all, any, user_define
  --rule.logics
    optional    object    body    Logic item of condition.
  --rule.repeat_count
    optional    string    body    重复次数
  --rule.repeat_range
    optional    string    body    执行时间段 2021-01-30T23:00:00Z+0800
  --rule.schedule_type
    optional    string    body    schedule type, second hours...
```

## 请求示例

1. 执行 `hcloud SA UpdatePlaybookRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA UpdatePlaybookRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "detail": "value",
          "name": "value"
        }
      ],
      "cron": "value",
      "expression_type": "value",
      "logics": "value",
      "repeat_count": "value",
      "repeat_range": "value",
      "schedule_type": "value"
    }
  },
  "path": {
    "project_id": "value",
    "rule_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SA UpdatePlaybookRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    string    -
  data.id
    string    Id value
  data.project_id
    string    Project id value
  data.rule
    string    Project id value
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "message": "Error message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
