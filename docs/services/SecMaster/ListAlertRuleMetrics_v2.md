# ListAlertRuleMetrics

告警规则总览

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/metrics`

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
hcloud SecMaster ListAlertRuleMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cu_usage.usage_category
    string    **参数解释**:
    目录
    - USAGE 使用
    
    **约束限制**
    不涉及
    **取值范围**:
    - USAGE
    
    **默认值**
    不涉及
  cu_usage.usage_metric.used
    string    已使用
  cu_usage.usage_metric.un_used
    string    未使用
  cu_usage.usage_metric.is_percentage
    boolean    是否百分比
  alert_severities.severity_category
    string    **参数解释**:
    目录
    - SEVERITY 严重性
    
    **约束限制**
    不涉及
    **取值范围**:
    - SEVERITY
    
    **默认值**
    不涉及
  alert_severities.metric.key
    string    **参数解释**:
    告警等级
    - TIPS 提示
    - LOW 低危
    - MEDIUM 中危
    - HIGH 高危
    - FATAL 致命
    
    **约束限制**
    不涉及
    **取值范围**:
    - TIPS
    - LOW
    - MEDIUM
    - HIGH
    - FATAL
    
    **默认值**
    不涉及
  alert_severities.metric.value
    integer    值
  metrics_status.metrics_category
    string    **参数解释**:
    目录指标
    - STATUS 状态
    
    **约束限制**
    不涉及
    **取值范围**:
    - STATUS
    
    **默认值**
    不涉及
  metrics_status.status_metric.enabled
    integer    已开启的数量
  metrics_status.status_metric.disabled
    integer    未开启的数量
  metrics_status.status_metric.error
    integer    错误的数量
  metrics_status.status_metric.is_percentage
    boolean    是否百分比
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_severities": {
    "metric": {
      "key": "FATAL",
      "value": 1
    },
    "severity_category": "SEVERITY"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
