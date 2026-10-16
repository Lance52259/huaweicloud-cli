# ShowHttpAccessControlRules

查询精准防护规则列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --name
    optional    string    query    规则名称
  --page
    optional    integer    query    分页查询参数，第page页
  --pagesize
    optional    integer    query    分页查询参数，每页显示pagesize条记录
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowHttpAccessControlRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpAccessControlRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpAccessControlRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items
    array    防护规则列表
  items.action
    string    -
  items.action.category
    string    操作类型。 
     - “block”：拦截。 
     - “pass”：放行。 
     - “log”：仅记录
  items.action.detail
    string    -
  items.action.detail.redirect_url
    string    返回页面重定向的url
  items.action.detail.response
    string    -
  items.action.detail.response.content
    string    内容
  items.action.detail.response.content_type
    string    内容类型
  items.action.followed_action_id
    string    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  items.conditions
    array    命中条件
  items.conditions.category
    string    字段类型。可选值为：url、custom_asn、custom_geoip、robot、user-agent、ip、params、cookie、referer、header、method、request_line、request、response_code、response_length、response_time、response_header、response_body
  items.conditions.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  items.conditions.contents
    array    内容列表
  items.conditions.index
    string    子字段：
     - 字段类型为url、custom_asn、custom_geoip、robot、user-agent、referer、request_line、method、request、response_code、response_length、response_time、response_body时，不需要传index参数  
     - 字段类型为params、cookie、header、response_header并且子字段为自定义时，index的值为自定义子字段
  items.conditions.logic_operation
    string    处理逻辑
  items.conditions.size
    integer    若防护规则涉及阈值，即使用该字段
  items.conditions.value_list_id
    string    引用表id
  items.description
    string    规则描述
  items.id
    string    规则id
  items.name
    string    规则名称
  items.policy_id
    string    规则所在策略id
  items.policy_name
    string    规则所在策略名称
  items.priority
    integer    优先级
  items.producer
    integer    创建来源
  items.start
    integer    生效时间
  items.status
    integer    规则开关状态
  items.terminal
    integer    失效时间
  items.time
    boolean    是否设定生效时间
  items.timestamp
    integer    创建规则时间戳
  total
    integer    策略下防护规则数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "total": 0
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
