# ShowBotMRule

查询BotM单条规则详情

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/{{rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    policyid
  --rule_id
    required    string    path    ruleid
```

## 请求示例

```bash
hcloud WAF ShowBotMRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    规则ID，唯一标识当前BotM规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    规则名称，用于标识当前BotM规则的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    规则描述，对当前BotM规则的功能说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  features.[N]
    array<string>    **参数解释：**
    规则列表，当前BotM规则包含的具体检测特征。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  category
    integer    **参数解释：**
    规则所属类别，标识规则的一级分类（如0表示基础检测类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  sub_category
    integer    **参数解释：**
    规则所属子类别，标识规则的二级分类（如0表示已知Bot子类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  defense_action
    integer    **参数解释：**
    规则对应的防护动作，标识触发规则后执行的动作（如0表示放行）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  created_time
    integer    **参数解释：**
    规则创建的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  modified_time
    integer    **参数解释：**
    规则更新的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    boolean    **参数解释：**
    规则目前是否被启用（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  interaction_confidence
    integer    **参数解释：**
    交互置信度，标识主动交互检测的置信度阈值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": 0,
  "created_time": 0,
  "defense_action": 0,
  "description": "string",
  "features": [
    "spider0",
    "spider1"
  ],
  "id": 0,
  "modified_time": 0,
  "name": "string",
  "status": true,
  "sub_category": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
