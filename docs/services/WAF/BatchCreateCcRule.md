# BatchCreateCcRule

选中多个策略为这些策略批量添加cc规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/cc`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --policyids
    optional    string    query    **参数解释：**
    策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action.category
    required    string    body    动作类型：
     - captcha：人机验证，阻断后用户需要输入正确的验证码，恢复正确的访问页面。
     -block：阻断。 
     - log: 仅记录 
     - dynamic_block: 上一个限速周期内，请求频率超过“限速频率”将被阻断，那么在下一个限速周期内，请求频率超过“放行频率”将被阻断。注：只有当cc防护规则模式为高级模式时才支持设置dynamic_block防护动作。
  --conditions.[N].category
    required    string    body    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - ip
     - ipv6
     - asn
     - params
     - cookie
     - referer
     - user-agent
     - header
     - response_code
     - response_header
     - response_body
     - request_body
     - method
     - tls_fingerprint
     - tls_ja3_fingerprint
    **默认取值：**
    不涉及
  --conditions.[N].logic_operation
    required    string    body    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  --limit_num
    required    integer    body    限制频率，单位为次，范围为1~2147483647
  --limit_period
    required    integer    body    限速周期，单位为秒，范围1~3600
  --mode
    required    integer    body    cc规则防护模式，对应console上的mode，现在只支持创建高级cc规则防护模式。 
     - 0：标准，只支持对域名的防护路径做限制。
     - 1：高级，支持对路径、IP、Cookie、Header、Params字段做限制。
  --policy_ids.[N]
    required    array<string>    body    添加规则的策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
  --tag_type
    required    string    body    **参数解释：**
    限速模式标识，用于指定区分单个Web访问者的判断依据
    **约束限制：**
    不涉及
    **取值范围：**
     - ip：IP限速，根据IP区分单个Web访问者
     - cookie：用户限速，根据Cookie键值区分单个Web访问者
     - header：用户限速，根据Header区分单个Web访问者
     - other：根据Referer（自定义请求访问的来源）字段区分单个Web访问者
     - policy：策略限速
     - domain：域名限速
     - url：url限速
    **默认取值：**
    不涉及
  --action.detail.response.content
    optional    string    body    防护页面内容
  --action.detail.response.content_type
    optional    string    body    **参数解释：**
    内容类型
    **约束限制：**
    不涉及
    **取值范围：**
     - text/html
     - text/xml
     - application/json
    **默认取值：**
    不涉及
  --cc_priority
    optional    integer    body    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
    本字段仅在非边缘安全场景生效
  --conditions.[N].contents.[N]
    optional    array<string>    body    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  --conditions.[N].index
    optional    string    body    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  --conditions.[N].value_list_id
    optional    string    body    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  --description
    optional    string    body    规则描述
  --domain_aggregation
    optional    boolean    body    是否开启域名聚合统计。
  --lock_time
    optional    integer    body    阻断时间，单位为秒，范围为0~65535。当“防护动作”选择“阻断”时，可设置阻断后恢复正常访问页面的时间。
  --name
    optional    string    body    规则名称
  --priority
    optional    integer    body    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：1到100。
    本字段仅在边缘安全场景生效
  --region_aggregation
    optional    boolean    body    是否开启全局计数。
  --tag_condition.category
    optional    string    body    用户标识字段，其值固定为referer
  --tag_condition.contents.[N]
    optional    array<string>    body    用户标识字段内容
  --tag_index
    optional    string    body    用户标识，当限速模式为用户限速(cookie或header)时，需要传该参数。 
     - 选择cookie时，设置cookie字段名，即用户需要根据网站实际情况配置唯一可识别Web访问者的cookie中的某属性变量名。用户标识的cookie，不支持正则，必须完全匹配。例如：如果网站使用cookie中的某个字段name唯一标识用户，那么可以选取name字段来区分Web访问者。 
     - 选择header时，设置需要防护的自定义HTTP首部，即用户需要根据网站实际情况配置可识别Web访问者的HTTP首部。
  --unlock_num
    optional    integer    body    放行频率，单位为次，范围为0~2147483647。只有当防护动作类型为dynamic_block时，才需要传该参数。
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateCcRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateCcRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value",
      "detail": {
        "response": {
          "content": "value",
          "content_type": "value"
        }
      }
    },
    "cc_priority": 1,
    "conditions": [
      {
        "category": "value",
        "contents": [
          {}
        ],
        "index": "value",
        "logic_operation": "value",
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
    "policy_ids": [
      {}
    ],
    "priority": 1,
    "region_aggregation": true,
    "tag_condition": {
      "category": "value",
      "contents": [
        {}
      ]
    },
    "tag_index": "value",
    "tag_type": "value",
    "unlock_num": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policyids": "value"
  }
}
```

```bash
hcloud WAF BatchCreateCcRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    规则名称
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  url
    string    当mode值为0时，该参数有返回值。规则应用的URL链接。
  prefix
    boolean    路径是否为前缀模式，当防护url以*结束，则为前缀模式。
  mode
    integer    cc规则防护模式，对应console上的mode，现在只支持创建高级cc规则防护模式。 
     - 0：标准，只支持对域名的防护路径做限制。
     - 1：高级，支持对路径、IP、Cookie、Header、Params字段做限制。
  status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  conditions.[N].category
    string    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - ip
     - ipv6
     - asn
     - params
     - cookie
     - referer
     - user-agent
     - header
     - response_code
     - response_header
     - response_body
     - request_body
     - method
     - tls_fingerprint
     - tls_ja3_fingerprint
    **默认取值：**
    不涉及
  conditions.[N].logic_operation
    string    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  conditions.[N].contents.[N]
    array<string>    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  conditions.[N].value_list_id
    string    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  conditions.[N].index
    string    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  action.category
    string    动作类型：
     - captcha：人机验证，阻断后用户需要输入正确的验证码，恢复正确的访问页面。
     -block：阻断。 
     - log: 仅记录 
     - dynamic_block: 上一个限速周期内，请求频率超过“限速频率”将被阻断，那么在下一个限速周期内，请求频率超过“放行频率”将被阻断。注：只有当cc防护规则模式为高级模式时才支持设置dynamic_block防护动作。
  action.detail.response.content_type
    string    **参数解释：**
    内容类型
    **约束限制：**
    不涉及
    **取值范围：**
     - text/html
     - text/xml
     - application/json
    **默认取值：**
    不涉及
  action.detail.response.content
    string    阻断页面内容
  tag_type
    string    **参数解释：**
    限速模式标识，用于指定区分单个Web访问者的判断依据
    **约束限制：**
    不涉及
    **取值范围：**
     - ip：IP限速，根据IP区分单个Web访问者
     - cookie：用户限速，根据Cookie键值区分单个Web访问者
     - header：用户限速，根据Header区分单个Web访问者
     - other：根据Referer（自定义请求访问的来源）字段区分单个Web访问者
     - policy：策略限速
     - domain：域名限速
     - url：url限速
    **默认取值：**
    不涉及
  tag_index
    string    用户标识，当限速模式为用户限速(cookie或header)时，需要传该参数。 
     - 选择cookie时，设置cookie字段名，即用户需要根据网站实际情况配置唯一可识别Web访问者的cookie中的某属性变量名。用户标识的cookie，不支持正则，必须完全匹配。例如：如果网站使用cookie中的某个字段name唯一标识用户，那么可以选取name字段来区分Web访问者。 
     - 选择header时，设置需要防护的自定义HTTP首部，即用户需要根据网站实际情况配置可识别Web访问者的HTTP首部。
  tag_condition.category
    string    用户标识字段，其值固定为referer
  tag_condition.contents.[N]
    array<string>    用户标识字段内容
  limit_num
    integer    限制频率，单位为次，范围为1~2147483647
  limit_period
    integer    限速周期，单位为秒，范围1~3600
  unlock_num
    integer    放行频率，单位为次，范围为0~2147483647。只有当防护动作类型为dynamic_block时，才需要传该参数。
  lock_time
    integer    阻断时间，单位为秒，范围为0~65535。当“防护动作”选择“阻断”时，可设置阻断后恢复正常访问页面的时间。
  domain_aggregation
    boolean    是否开启域名聚合统计。
  region_aggregation
    boolean    是否开启全局计数。
  description
    string    规则描述
  total_num
    integer    该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  unaggregation
    boolean    该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  aging_time
    integer    规则老化时间，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  producer
    integer    规则创建对象，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  timestamp
    integer    创建规则时间戳
  priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：1到100。
    本字段仅在边缘安全场景生效
  cc_priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
    本字段仅在非边缘安全场景生效
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "block",
    "detail": {
      "response": {
        "content": "dddd",
        "content_type": "text/html"
      }
    }
  },
  "aging_time": 0,
  "conditions": [
    {
      "category": "url",
      "contents": [
        "abcde"
      ],
      "logic_operation": "contain"
    }
  ],
  "description": "aa",
  "limit_num": 9,
  "limit_period": 60,
  "lock_time": 0,
  "mode": 1,
  "name": "test1",
  "policyid": "c467ec81836e4e9391102ad5e5949bb9",
  "producer": 1,
  "status": 1,
  "tag_index": "da",
  "tag_type": "cookie",
  "timestamp": 1761113849039,
  "total_num": 0,
  "unaggregation": false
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
