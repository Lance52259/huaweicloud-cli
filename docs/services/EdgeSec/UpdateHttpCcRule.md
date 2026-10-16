# UpdateHttpCcRule

更新cc规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/cc-rule/{{rule_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --rule_id
    required    string    path    cc规则id
  --action.category
    required    string    body    操作类型。 
     - “block”：拦截。 
     - “pass”：放行。 
     - “log”：仅记录
  --conditions.[N].category
    required    string    body    防护规则字段
  --conditions.[N].logic_operation
    required    string    body    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  --limit_num
    required    integer    body    单个用户的周期内请求次数
  --limit_period
    required    integer    body    限速周期
  --mode
    required    integer    body    cc规则防护模式，现在只支持创建高级cc规则防护模式。 
     - 0：标准，只支持对域名的防护路径做限制。
     - 1：高级，支持对路径、IP、Cookie、Header、Params字段做限制。
  --name
    required    string    body    规则名称
  --priority
    required    integer    body    cc规则优先级，越大优先级越高，默认1
  --tag_type
    required    string    body    限速模式： 
     - ip：IP限速，根据IP区分单个Web访问者。 
     - cookie：用户限速，根据Cookie键值区分单个Web访问者 
     - header：用户限速，根据Header区分单个Web访问者。 
     - ip_segment_c：根据IP C段区分单个Web访问者。
  --action.detail.redirect_url
    optional    string    body    返回页面重定向的url
  --action.detail.response.content
    optional    string    body    内容
  --action.detail.response.content_type
    optional    string    body    内容类型
  --action.followed_action_id
    optional    string    body    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    - 1：所有子字段
    - 2：任意子字段
  --conditions.[N].contents.[N]
    optional    array<string>    body    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  --conditions.[N].index
    optional    string    body    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  --conditions.[N].size
    optional    integer    body    若防护规则涉及阈值，即使用该字段
  --conditions.[N].value_list_id
    optional    string    body    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  --description
    optional    string    body    规则描述，最长512字符
  --domain_aggregation
    optional    boolean    body    是否聚合域名
  --lock_time
    optional    integer    body    锁定时长
  --period_type
    optional    string    body    period每日生效时间类型，目前只有day
  --start
    optional    integer    body    customize生效时间区间开始
  --status
    optional    integer    body    规则开关状态
  --tag_condition.category
    optional    string    body    防护规则字段
  --tag_condition.check_all_indexes_logic
    optional    integer    body    - 1：所有子字段
    - 2：任意子字段
  --tag_condition.contents.[N]
    optional    array<string>    body    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  --tag_condition.index
    optional    string    body    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  --tag_condition.logic_operation
    optional    string    body    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  --tag_condition.size
    optional    integer    body    若防护规则涉及阈值，即使用该字段
  --tag_condition.value_list_id
    optional    string    body    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  --tag_index
    optional    string    body    用户标识，当限速模式为用户限速(cookie或header)时，需要传该参数。 
     - 选择cookie时，设置cookie字段名，即用户需要根据网站实际情况配置唯一可识别Web访问者的cookie中的某属性变量名。用户标识的cookie，不支持正则，必须完全匹配。例如：如果网站使用cookie中的某个字段name唯一标识用户，那么可以选取name字段来区分Web访问者。 
     - 选择header时，设置需要防护的自定义HTTP首部，即用户需要根据网站实际情况配置可识别Web访问者的HTTP首部。
  --terminal
    optional    integer    body    customize生效时间区间结束
  --time_mode
    optional    string    body    生效模式
  --time_range.[N].end
    optional    integer    body    period每日生效时间区间结束
  --time_range.[N].st
    optional    integer    body    period每日生效时间区间开始
  --total_num
    optional    integer    body    所有用户的周期内请求次数
  --unlock_num
    optional    integer    body    放行次数
  --value_case
    optional    boolean    body    区分大小写，默认不区分false，统一存放小写
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpCcRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpCcRule --skeleton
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
    "domain_aggregation": true,
    "limit_num": 1,
    "limit_period": 1,
    "lock_time": 1,
    "mode": 1,
    "name": "value",
    "period_type": "value",
    "priority": 1,
    "start": 1,
    "status": 1,
    "tag_condition": {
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
    "tag_index": "value",
    "tag_type": "value",
    "terminal": 1,
    "time_mode": "value",
    "time_range": [
      {
        "end": 1,
        "st": 1
      }
    ],
    "total_num": 1,
    "unlock_num": 1,
    "value_case": true
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpCcRule --cli-profile=profileName --cli-jsonInput=request.json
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
    array    条件列表参数较为复杂，存在级联关系，建议同时使用控制台上的添加误报屏蔽规则，单击F12键查看路径后缀为/cc-rule，方法为POST的请求参数，便于理解参数的填写
  conditions.category
    string    防护规则字段
  conditions.check_all_indexes_logic
    integer    - 1：所有子字段
    - 2：任意子字段
  conditions.contents
    array    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  conditions.index
    string    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  conditions.logic_operation
    string    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  conditions.size
    integer    若防护规则涉及阈值，即使用该字段
  conditions.value_list_id
    string    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  description
    string    规则描述
  domain_aggregation
    boolean    是否聚合域名
  id
    string    规则id
  limit_num
    integer    单个用户的周期内请求次数
  limit_period
    integer    限速周期
  lock_time
    integer    锁定时长
  mode
    integer    规则类型（0：标准/1：高级）
  name
    string    规则名称
  period_type
    string    period每日生效时间类型，目前只有day
  policy_id
    string    规则所在策略id
  policy_name
    string    规则所在策略名称
  priority
    integer    cc规则优先级，越大优先级越高，默认1
  producer
    integer    创建来源
  start
    integer    customize生效时间区间开始
  status
    integer    规则开关状态
  tag_condition
    string    -
  tag_condition.category
    string    防护规则字段
  tag_condition.check_all_indexes_logic
    integer    - 1：所有子字段
    - 2：任意子字段
  tag_condition.contents
    array    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  tag_condition.index
    string    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  tag_condition.logic_operation
    string    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  tag_condition.size
    integer    若防护规则涉及阈值，即使用该字段
  tag_condition.value_list_id
    string    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  tag_index
    string    防护模式标签
  tag_type
    string    防护模式
  terminal
    integer    customize生效时间区间结束
  time_mode
    string    生效模式
  time_range
    array    period每日生效时间区间
  time_range.end
    integer    period每日生效时间区间结束
  time_range.st
    integer    period每日生效时间区间开始
  timestamp
    integer    创建规则时间戳
  total_num
    integer    所有用户的周期内请求次数
  unlock_num
    integer    放行次数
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
      "category": "url",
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
  "domain_aggregation": true,
  "id": "string",
  "limit_num": 0,
  "limit_period": 0,
  "lock_time": 0,
  "mode": 0,
  "name": "string",
  "period_type": "string",
  "policy_id": "string",
  "policy_name": "string",
  "priority": 0,
  "producer": 0,
  "start": 0,
  "status": 0,
  "tag_condition": {
    "category": "url",
    "check_all_indexes_logic": 0,
    "contents": [
      "string"
    ],
    "index": "string",
    "logic_operation": "string",
    "size": 0,
    "value_list_id": "string"
  },
  "tag_index": "string",
  "tag_type": "string",
  "terminal": 0,
  "time_mode": "string",
  "time_range": [
    {
      "end": 0,
      "st": 0
    }
  ],
  "timestamp": 0,
  "total_num": 0,
  "unlock_num": 0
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
