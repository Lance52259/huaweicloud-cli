# ShowHttpAccessControlRule

查询精准防护规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule/{{rule_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_id
    required    string    path    策略id
  --rule_id
    required    string    path    防护规则id
```

## 请求示例

```bash
hcloud EdgeSec ShowHttpAccessControlRule --cli-profile=profileName --policy_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  name
    string    规则名称
  policy_id
    string    规则所在策略id
  policy_name
    string    规则所在策略名称
  timestamp
    integer    创建规则时间戳
  description
    string    规则描述
  status
    integer    规则开关状态
  time
    boolean    是否设定生效时间
  start
    integer    生效时间
  terminal
    integer    失效时间
  priority
    integer    优先级
  conditions.[N].category
    string    字段类型。可选值为：url、custom_asn、custom_geoip、robot、user-agent、ip、params、cookie、referer、header、method、request_line、request、response_code、response_length、response_time、response_header、response_body
  conditions.[N].index
    string    子字段：
     - 字段类型为url、custom_asn、custom_geoip、robot、user-agent、referer、request_line、method、request、response_code、response_length、response_time、response_body时，不需要传index参数  
     - 字段类型为params、cookie、header、response_header并且子字段为自定义时，index的值为自定义子字段
  conditions.[N].contents.[N]
    array<string>    内容列表
  conditions.[N].logic_operation
    string    处理逻辑
  conditions.[N].value_list_id
    string    引用表id
  conditions.[N].size
    integer    若防护规则涉及阈值，即使用该字段
  conditions.[N].check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  action.category
    string    操作类型。 
     - “block”：拦截。 
     - “pass”：放行。 
     - “log”：仅记录
  action.followed_action_id
    string    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  action.detail.redirect_url
    string    返回页面重定向的url
  action.detail.response.content_type
    string    内容类型
  action.detail.response.content
    string    内容
  producer
    integer    创建来源
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "string",
    "detail": {
      "redirect_url": "string",
      "response": {
        "content": "string",
        "content_type": "string"
      }
    },
    "followed_action_id": "string"
  },
  "conditions": [
    {
      "category": "string",
      "check_all_indexes_logic": 0,
      "contents": [
        "string"
      ],
      "index": "string",
      "logic_operation": "string",
      "size": 0,
      "value_list_id": "string"
    }
  ],
  "description": "string",
  "id": "string",
  "name": "string",
  "policy_id": "string",
  "policy_name": "string",
  "priority": 0,
  "producer": 0,
  "start": 0,
  "status": 0,
  "terminal": 0,
  "time": true,
  "timestamp": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
