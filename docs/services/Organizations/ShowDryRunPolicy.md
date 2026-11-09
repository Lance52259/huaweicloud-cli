# ShowDryRunPolicy

检索试运行策略的相关信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/dry-run-policies/{{policy_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --policy_id
    required    string    path    策略的唯一标识符（ID）。
```

## 请求示例

```bash
hcloud Organizations ShowDryRunPolicy --cli-profile=profileName --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy.content
    string    策略的文本内容。
  policy.policy_summary.is_builtin
    boolean    一个布尔值，指示指定的策略是否为系统策略。如果为true，即为系统策略，则可以将策略附加到根、组织单元或账号，但不能编辑它。
  policy.policy_summary.description
    string    策略说明。
  policy.policy_summary.id
    string    策略的唯一标识符（ID）。
  policy.policy_summary.urn
    string    策略的统一资源名称。
  policy.policy_summary.name
    string    策略的名称。
  policy.policy_summary.type
    string    策略的类型,service_control_policy：服务控制策略；tag_policy：标签策略。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "auto0923161647582JIeTPolicydesc",
      "id": "p-scnsbv8byvfjp612ooojkdamzcgtp6l9",
      "is_builtin": false,
      "name": "auto0923161647583CXosPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
