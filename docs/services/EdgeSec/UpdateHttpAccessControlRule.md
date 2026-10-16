# UpdateHttpAccessControlRule

更新精准防护规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule/{{rule_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --rule_id
    required    string    path    防护规则id
  --action.category
    required    string    body    操作类型。 
     - “block”：拦截。 
     - “pass”：放行。 
     - “log”：仅记录
  --name
    required    string    body    规则名称
  --priority
    required    integer    body    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：1到100。
  --time_mode
    required    string    body    生效模式
  --action.detail.redirect_url
    optional    string    body    返回页面重定向的url
  --action.detail.response.content
    optional    string    body    内容
  --action.detail.response.content_type
    optional    string    body    内容类型
  --action.followed_action_id
    optional    string    body    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  --conditions.[N].category
    optional    string    body    字段类型。可选值为：url、custom_asn、custom_geoip、robot、user-agent、ip、params、cookie、referer、header、method、request_line、request、response_code、response_length、response_time、response_header、response_body
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    1.所有子字段/2.任意子字段
  --conditions.[N].contents.[N]
    optional    array<string>    body    内容列表
  --conditions.[N].index
    optional    string    body    子字段：
     - 字段类型为url、custom_asn、custom_geoip、robot、user-agent、referer、request_line、method、request、response_code、response_length、response_time、response_body时，不需要传index参数  
     - 字段类型为params、cookie、header、response_header并且子字段为自定义时，index的值为自定义子字段
  --conditions.[N].logic_operation
    optional    string    body    处理逻辑
  --conditions.[N].size
    optional    integer    body    若防护规则涉及阈值，即使用该字段
  --conditions.[N].value_list_id
    optional    string    body    引用表id
  --description
    optional    string    body    规则描述，最长512字符
  --period_type
    optional    string    body    time_mode为period时必传，每日生效时间类型，目前只有day
  --start
    optional    integer    body    生效时间
  --status
    optional    integer    body    规则开关状态
  --terminal
    optional    integer    body    失效时间
  --time_range.[N].end
    optional    integer    body    period每日生效时间区间结束
  --time_range.[N].st
    optional    integer    body    period每日生效时间区间开始
  --time_zone
    optional    string    body    time_mode为period时必传，时区，例如：UTC+8
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpAccessControlRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpAccessControlRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value",
      "detail": {
        "redirect_url": "value",
        "response": {
          "content": "value",
          "content_type": "value"
        }
      },
      "followed_action_id": "value"
    },
    "conditions": [
      {
        "category": "value",
        "check_all_indexes_logic": 1,
        "contents": [
          {}
        ],
        "index": "value",
        "logic_operation": "value",
        "size": 1,
        "value_list_id": "value"
      }
    ],
    "description": "value",
    "name": "value",
    "period_type": "value",
    "priority": 1,
    "start": 1,
    "status": 1,
    "terminal": 1,
    "time_mode": "value",
    "time_range": [
      {
        "end": 1,
        "st": 1
      }
    ],
    "time_zone": "value"
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpAccessControlRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    -
  action.category
    string    操作类型。 
     - “block”：拦截。 
     - “pass”：放行。 
     - “log”：仅记录
  action.detail
    string    -
  action.detail.redirect_url
    string    返回页面重定向的url
  action.detail.response
    string    -
  action.detail.response.content
    string    内容
  action.detail.response.content_type
    string    内容类型
  action.followed_action_id
    string    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  conditions
    array    命中条件
  conditions.category
    string    字段类型。可选值为：url、custom_asn、custom_geoip、robot、user-agent、ip、params、cookie、referer、header、method、request_line、request、response_code、response_length、response_time、response_header、response_body
  conditions.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  conditions.contents
    array    内容列表
  conditions.index
    string    子字段：
     - 字段类型为url、custom_asn、custom_geoip、robot、user-agent、referer、request_line、method、request、response_code、response_length、response_time、response_body时，不需要传index参数  
     - 字段类型为params、cookie、header、response_header并且子字段为自定义时，index的值为自定义子字段
  conditions.logic_operation
    string    处理逻辑
  conditions.size
    integer    若防护规则涉及阈值，即使用该字段
  conditions.value_list_id
    string    引用表id
  description
    string    规则描述
  id
    string    规则id
  name
    string    规则名称
  policy_id
    string    规则所在策略id
  policy_name
    string    规则所在策略名称
  priority
    integer    优先级
  producer
    integer    创建来源
  start
    integer    生效时间
  status
    integer    规则开关状态
  terminal
    integer    失效时间
  time
    boolean    是否设定生效时间
  timestamp
    integer    创建规则时间戳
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
