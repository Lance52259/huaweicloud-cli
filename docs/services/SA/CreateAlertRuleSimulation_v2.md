# CreateAlertRuleSimulation

Simulate alert rule

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/simulation`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace_id
  --from
    required    integer    body    from
  --pipe_id
    required    string    body    pipe_id
  --query
    required    string    body    query
  --to
    required    integer    body    from
  --triggers.[N].expression
    required    string    body    expression
  --event_grouping
    optional    boolean    body    event_grouping
  --query_type
    optional    string    body    query_type. SQL, CBSL.
  --triggers.[N].accumulated_times
    optional    integer    body    accumulated_times
  --triggers.[N].mode
    optional    string    body    mode. COUNT.
  --triggers.[N].operator
    optional    string    body    operator. EQ equal, NE not equal, GT greater than, LT less than.
  --triggers.[N].severity
    optional    string    body    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CreateAlertRuleSimulation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreateAlertRuleSimulation/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_grouping": true,
    "from": 1,
    "pipe_id": "ead2769b-afb0-45dd-b9fa-a2953e6ac82f",
    "query": "value",
    "query_type": "value",
    "to": 1,
    "triggers": [
      {
        "accumulated_times": 1,
        "expression": "value",
        "mode": "value",
        "operator": "value",
        "severity": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA CreateAlertRuleSimulation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_count
    integer    alert_count
  severity
    string    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_count": 0,
  "severity": "TIPS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
