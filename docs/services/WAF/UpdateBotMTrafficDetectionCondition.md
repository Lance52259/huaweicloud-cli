# UpdateBotMTrafficDetectionCondition

更新BotM流量检测条件

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/traffic-detection-condition/{{condition_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --condition_id
    required    string    path    流量检测条件Id
  --policy_id
    required    string    path    policyId
  --condition.id
    optional    string    body    **参数解释：**
    Id，唯一标识当前流量检测条件。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.logical_operator
    optional    string    body    **参数解释：**
    逻辑运算符，标识匹配条件的逻辑关系（如contain表示包含）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.match_contents.[N]
    optional    array<string>    body    **参数解释：**
    匹配内容，符合筛选条件的具体值列表（如特定URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.match_field
    optional    string    body    **参数解释：**
    匹配字段（类别），标识流量筛选的字段类型（如url表示URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.match_field_index
    optional    string    body    **参数解释：**
    子字段，匹配字段的细分维度（如无则不填）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.value_list_res
    optional    string    body    **参数解释：**
    引用表Id，关联预设的匹配内容列表ID（如无则不填）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateBotMTrafficDetectionCondition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateBotMTrafficDetectionCondition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "id": "value",
      "logical_operator": "value",
      "match_contents": [
        {}
      ],
      "match_field": "value",
      "match_field_index": "value",
      "value_list_res": "value"
    }
  },
  "path": {
    "condition_id": "value",
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateBotMTrafficDetectionCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    Id，唯一标识当前流量检测条件。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  match_field
    string    **参数解释：**
    匹配字段（类别），标识流量筛选的字段类型（如url表示URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  match_field_index
    string    **参数解释：**
    子字段，匹配字段的细分维度（如无则不填）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  logical_operator
    string    **参数解释：**
    逻辑运算符，标识匹配条件的逻辑关系（如contain表示包含）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  match_contents.[N]
    array<string>    **参数解释：**
    匹配内容，符合筛选条件的具体值列表（如特定URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  value_list_res
    string    **参数解释：**
    引用表Id，关联预设的匹配内容列表ID（如无则不填）。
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
  "id": "",
  "logical_operator": "contain",
  "match_contents": [
    "aa"
  ],
  "match_field": "url",
  "match_field_index": "string",
  "value_list_res": "55454"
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
