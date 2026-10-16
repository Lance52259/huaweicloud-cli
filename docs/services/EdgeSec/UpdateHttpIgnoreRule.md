# UpdateHttpIgnoreRule

更新误报屏蔽规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/ignore-rule/{{rule_id}}`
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
  --conditions.[N].category
    required    string    body    字段类型，可选值有ip、url、params、cookie、header
  --conditions.[N].contents.[N]
    required    array<string>    body    内容列表
  --conditions.[N].logic_operation
    required    string    body    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  --domains.[N]
    required    array<string>    body    防护域名或防护网站，数组长度为0时，代表规则对全部域名或防护网站生效
  --mode
    required    integer    body    误报屏蔽模式，默认为0即旧模式
  --rule
    required    string    body    需要屏蔽的规则，可屏蔽一个或者多个，屏蔽多个时使用半角符;分隔 
     - 当需要屏蔽某一条内置规则时，该参数值为该内置规则id,可以在Web应用防火墙控制台的防护策略->策略名称->Web基础防护的高级设置->防护规则中查询；也可以在防护事件的事件详情中查询内置规则id 
     - 当需要屏蔽web基础防护某一类规则时，该参数值为需要屏蔽的web基础防护某一类规则名。其中，xss：xss攻击；webshell：网站木马；vuln：其他类型攻击；sqli：sql注入攻击；robot：恶意爬虫；rfi：远程文件包含；lfi：本地文件包含；cmdi：命令注入攻击 
     - 当需要屏蔽Web基础防护模块，该参数值为：all 
     - 当需要屏蔽规则为所有检测模块时，该参数值为：bypass
  --advanced.category
    optional    string    body    字段类型，可选值有ip、url、params、cookie、header
  --advanced.check_all_indexes_logic
    optional    integer    body    1.所有子字段/2.任意子字段
  --advanced.contents.[N]
    optional    array<string>    body    内容列表
  --advanced.index
    optional    string    body    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  --advanced.logic_operation
    optional    string    body    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  --advanced.size
    optional    integer    body    若防护规则涉及阈值，即使用该字段
  --advanced.value_list_id
    optional    string    body    引用表id
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    1.所有子字段/2.任意子字段
  --conditions.[N].index
    optional    string    body    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  --conditions.[N].size
    optional    integer    body    若防护规则涉及阈值，即使用该字段
  --conditions.[N].value_list_id
    optional    string    body    引用表id
  --description
    optional    string    body    规则描述，最长512字符
  --name
    optional    string    body    规则名称
  --status
    optional    integer    body    规则开关状态
  --url
    optional    string    body    误报路径
  --url_logic
    optional    string    body    屏蔽规则url类型（前缀：prefix，等于：equal）
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpIgnoreRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpIgnoreRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "advanced": {
      "category": "value",
      "check_all_indexes_logic": 1,
      "contents": [
        {}
      ],
      "index": "value",
      "logic_operation": "value",
      "size": 1,
      "value_list_id": "value"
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
    "domains": [
      {}
    ],
    "mode": 1,
    "name": "value",
    "rule": "value",
    "status": 1,
    "url": "value",
    "url_logic": "value"
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  advanced
    string    -
  advanced.category
    string    字段类型，可选值有ip、url、params、cookie、header
  advanced.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  advanced.contents
    array    内容列表
  advanced.index
    string    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  advanced.logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  advanced.size
    integer    若防护规则涉及阈值，即使用该字段
  advanced.value_list_id
    string    引用表id
  clear_time
    integer    上一次命中次数清零时间戳
  conditions
    array    命中条件
  conditions.category
    string    字段类型，可选值有ip、url、params、cookie、header
  conditions.check_all_indexes_logic
    integer    1.所有子字段/2.任意子字段
  conditions.contents
    array    内容列表
  conditions.index
    string    字段类型为ip且子字段为客户端ip时，不需要传index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for；字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  conditions.logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  conditions.size
    integer    若防护规则涉及阈值，即使用该字段
  conditions.value_list_id
    string    引用表id
  description
    string    规则描述
  domains
    array    域名列表
  hit_num
    integer    命中次数
  id
    string    规则id
  mode
    integer    误报屏蔽模式，默认为0即旧模式
  name
    string    规则名称
  policy_id
    string    规则所在策略id
  policy_name
    string    规则所在策略名称
  rule
    string    规则编号
  status
    integer    规则开关状态
  timestamp
    integer    创建规则时间戳
  update_time
    integer    最后更新时间戳
  url
    string    误报路径
  url_logic
    string    屏蔽规则url类型（前缀：prefix，等于：equal）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
