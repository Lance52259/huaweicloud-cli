# UpdatePlaybookRule

Update rule.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/rules/{{rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SA UpdatePlaybookRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA UpdatePlaybookRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rule": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "detail": "Funcion : XXX",
          "name": "logic1"
        }
      ],
      "cron": "*/5 * * * * ?",
      "expression_type": "all",
      "logics": "['logic1', 'and', ['logic2', 'or', 'logic3'], 'or', 'logic4']",
      "repeat_count": 1,
      "repeat_range": "2021-01-30T23:00:00Z+0800~2021-01-30T23:00:00Z+0800",
      "schedule_type": "second"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA UpdatePlaybookRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
