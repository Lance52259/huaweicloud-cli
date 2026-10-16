# ShowHttpCcRule

查询cc规则

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/http/policies/{{policy_id}}/cc-rule/{{rule_id}}`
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
```

## 请求示例

```bash
hcloud EdgeSec ShowHttpCcRule --cli-profile=profileName --policy_id=value --rule_id=value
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
