# ShowHttpIgnoreRules

查询误报屏蔽规则列表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/ignore-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --page
    optional    integer    query    分页查询参数，第page页
  --pagesize
    optional    integer    query    分页查询参数，每页显示pagesize条记录
  --rule
    optional    string    query    不检测模块类型
  --status
    optional    integer    query    规则开关状态
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowHttpIgnoreRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpIgnoreRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "page": 1,
    "pagesize": 1,
    "rule": "value",
    "status": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpIgnoreRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items
    array    防护规则列表
  items.advanced
    string    -
  items.advanced.category
    string    字段类型，可选值有ip、url、params、cookie、header
  items.advanced.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  items.advanced.contents
    array    内容列表
  items.advanced.index
    string    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  items.advanced.logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  items.advanced.size
    integer    若防护规则涉及阈值，即使用该字段
  items.advanced.value_list_id
    string    引用表id
  items.clear_time
    integer    上一次命中次数清零时间戳
  items.conditions
    array    命中条件
  items.conditions.category
    string    字段类型，可选值有ip、url、params、cookie、header
  items.conditions.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  items.conditions.contents
    array    内容列表
  items.conditions.index
    string    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  items.conditions.logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  items.conditions.size
    integer    若防护规则涉及阈值，即使用该字段
  items.conditions.value_list_id
    string    引用表id
  items.description
    string    规则描述
  items.domains
    array    域名列表
  items.hit_num
    integer    命中次数
  items.id
    string    规则id
  items.mode
    integer    误报屏蔽模式，默认为0即旧模式
  items.name
    string    规则名称
  items.policy_id
    string    规则所在策略id
  items.policy_name
    string    规则所在策略名称
  items.rule
    string    规则编号
  items.status
    integer    规则开关状态
  items.timestamp
    integer    创建规则时间戳
  items.update_time
    integer    最后更新时间戳
  items.url
    string    误报路径
  items.url_logic
    string    屏蔽规则url类型（前缀：prefix，等于：equal）
  total
    integer    策略下防护规则数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "advanced": {
        "category": "string",
        "check_all_indexes_logic": 0,
        "contents": [
          "string"
        ],
        "index": "string",
        "logic_operation": "string",
        "size": 0,
        "value_list_id": "string"
      },
      "clear_time": 0,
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
      "domains": [
        "string"
      ],
      "hit_num": 0,
      "id": "string",
      "mode": 0,
      "name": "string",
      "policy_id": "string",
      "policy_name": "string",
      "rule": "string",
      "status": 0,
      "timestamp": 0,
      "update_time": 0,
      "url": "string",
      "url_logic": "string"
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
