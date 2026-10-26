# ResumePauseAiPolicies

启用、停用策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ai/policy/operate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enabled
    required    boolean    body    **参数解释**:
    是否启用
    **约束限制**:
    必填
    **取值范围**:
    - false：否
    - true：是
    
    **默认取值**:
    不涉及
  --policy_id
    required    string    body    **参数解释**:
    策略ID
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-20位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ResumePauseAiPolicies --cli-profile=profileName --project_id=value --enabled=true --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
