# ListAlertRuleMetrics

List alert rule metrics

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace_id
```

## 请求示例

```bash
hcloud SA ListAlertRuleMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    string    -
  {*}.category
    string    category. GROUP_COUNT
  {*}.metric
    object    metric
  {*}.metric.{*}
    number    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "severity": {
    "category": "GROUP_COUNT",
    "metric": {
      "FATAL": 5,
      "HIGH": 4,
      "LOW": 2,
      "MEDIUM": 3,
      "TIPS": 1
    }
  },
  "status": {
    "category": "GROUP_COUNT",
    "metric": {
      "DISABLED": 2,
      "ENABLED": 8
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
