# ListAlertRuleMetrics

告警规则总览

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间 ID
```

## 请求示例

```bash
hcloud SecMaster ListAlertRuleMetrics/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    **参数解释**:
    指标类型
    - GROUP_COUNT 分组数量
    
    **约束限制**
    不涉及
    **取值范围**:
    - GROUP_COUNT
    
    **默认值**
    不涉及
  metric.{*}
    number    指标值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
