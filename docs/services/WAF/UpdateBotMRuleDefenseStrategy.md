# UpdateBotMRuleDefenseStrategy

更新BotM行为检测规则的防护策略

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/rule/defense-strategy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    policyId
  --high.defense_action
    optional    integer    body    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --high.threshold
    optional    integer    body    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --low.defense_action
    optional    integer    body    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --low.threshold
    optional    integer    body    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --medium.defense_action
    optional    integer    body    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --medium.threshold
    optional    integer    body    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateBotMRuleDefenseStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateBotMRuleDefenseStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "high": {
      "defense_action": 1,
      "threshold": 1
    },
    "low": {
      "defense_action": 1,
      "threshold": 1
    },
    "medium": {
      "defense_action": 1,
      "threshold": 1
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateBotMRuleDefenseStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    **参数解释：**
    结果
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
  "result": true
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
