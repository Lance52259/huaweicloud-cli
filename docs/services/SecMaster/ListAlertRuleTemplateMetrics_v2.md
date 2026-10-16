# ListAlertRuleTemplateMetrics

列出告警规则模板总览

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListAlertRuleTemplateMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  severity.metric.HIGH
    integer    HIGH等级数量
  severity.metric.TIPS
    integer    TIPS等级数量
  severity.metric.FATAL
    integer    FATAL等级数量
  severity.metric.LOW
    integer    LOW等级数量
  severity.metric.MEDIUM
    integer    MEDIUM等级数量
  severity.category
    string    分类方式
  status.metric.activity
    integer    活跃状态数量
  status.metric.ENABLED
    integer    启用状态数量
  status.metric.DISABLED
    integer    禁用状态数量
  status.category
    string    分类方式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "severity": {
    "category": "GROUP_COUNT",
    "metric": {
      "FATAL": 1,
      "HIGH": 32,
      "LOW": 1,
      "MEDIUM": 43,
      "TIPS": 1
    }
  },
  "status": {
    "category": "GROUP_COUNT",
    "metric": {
      "ENABLED": 78,
      "activity": 11
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
