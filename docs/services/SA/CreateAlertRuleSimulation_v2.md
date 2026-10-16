# CreateAlertRuleSimulation

Simulate alert rule

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/simulation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SA CreateAlertRuleSimulation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreateAlertRuleSimulation/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "event_grouping": true,
    "from": 1,
    "pipe_id": "value",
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

```bash
hcloud SA CreateAlertRuleSimulation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
