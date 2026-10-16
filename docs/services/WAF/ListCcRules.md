# ListCcRules

查询cc规则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{policy_id}}/cc`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --category
    optional    string    query    **参数解释：**
    防护动作
    **取值范围：**
    - block: 拦截，表示超过“限速频率”将直接拦截。
    - log：仅记录，表示超过“限速频率”将只记录不拦截。
    - captcha：表示超过“限速频率”后弹出验证码，进行人机验证，完成验证后，请求将不受访问限制。人机验证目前支持英文。
    - dynamic_block：上一个限速周期内，请求频率超过“限速频率”将被拦截，那么在下一个限速周期内，请求频率超过“放行频率”将被拦截。
    - advanced_captcha：高阶人机验证，表示超过“限速频率”后弹出验证码，进行人机验证。
    - js_challenge：要求客户端完成一段脚本的执行或验证，从而验证请求来源的合法性。
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --limit
    optional    integer    query    **参数解释：**
    查询返回记录的数量限制，与参数offset一起使用，如果offset未设置值，则limit无效
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 65535]
    **默认取值：**
    10
  --name
    optional    string    query    规则名称
  --offset
    optional    integer    query    **参数解释：**
    偏移量，表示查询该偏移量之后的记录，与参数limit一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 65535]
    **默认取值：**
    不涉及
  --page
    optional    integer    query    **参数解释：**
    当前页码，与参数pagesize一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 记录数/pagesize]
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    每页大小，与参数page一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 2147483647]
    **默认取值：**
    1000
  --status
    optional    integer    query    规则的开启状态，1表示开启，0表示关闭
  --tag_type
    optional    string    query    **参数解释：**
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
```

## 请求示例

1. 执行 `hcloud WAF ListCcRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListCcRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "page": 1,
    "pagesize": 1,
    "status": 1,
    "tag_type": "value"
  }
}
```

```bash
hcloud WAF ListCcRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    Number of rules in the policy
  items.[N].policyname
    string    **参数解释：**
    策略名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：1到100。
    本字段仅在边缘安全场景生效
  items.[N].cc_priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
    本字段仅在非边缘安全场景生效
  items.[N].name
    string    规则名称
  items.[N].id
    string    Rule ID.
  items.[N].policyid
    string    Policy ID.
  items.[N].url
    string    当mode值为0时，该参数有返回值。规则应用的URL链接，不包含域名。
  items.[N].prefix
    boolean    路径是否为前缀模式，当防护url以*结束，则为前缀模式。当mode值为0时，该参数有返回值。
  items.[N].mode
    integer    cc规则防护模式，对应console上的mode，现在只支持创建高级cc规则防护模式。 
     - 0：标准，只支持对域名的防护路径做限制。
     - 1：高级，支持对路径、IP、Cookie、Header、Params字段做限制。
  items.[N].status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  items.[N].conditions.[N].category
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
  items.[N].conditions.[N].logic_operation
    string    条件列表匹配逻辑。 
     -  如果字段类型category是url， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、 not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal或者len_not_equal 
     - 如果字段类型category是ip或者ipv6，匹配逻辑可以为： equal、not_equal、equal_any或者not_equal_all 
     - 如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 contain_any、 not_contain_all、 equal_any、not_equal_all、 equal_any、 not_equal_all、 prefix_any、 not_prefix_all、 suffix_any、 not_suffix_all、 len_greater、 len_less、len_equal、len_not_equal、、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  items.[N].conditions.[N].contents.[N]
    array<string>    条件列表逻辑匹配内容。当logic_operation参数不以any或者all结尾时，需要传该参数。
  items.[N].conditions.[N].value_list_id
    string    引用表id。当logic_operation参数以any或者all结尾时，需要传该参数。此外，引用表类型要与category类型保持一致。
  items.[N].conditions.[N].index
    string    子字段，当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
  items.[N].action.category
    string    动作类型：
     - captcha：人机验证，阻断后用户需要输入正确的验证码，恢复正确的访问页面。
     -block：阻断。 
     - log: 仅记录 
     - dynamic_block: 上一个限速周期内，请求频率超过“限速频率”将被阻断，那么在下一个限速周期内，请求频率超过“放行频率”将被阻断。注：只有当cc防护规则模式为高级模式时才支持设置dynamic_block防护动作。
  items.[N].action.detail.response.content_type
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
  items.[N].action.detail.response.content
    string    阻断页面内容
  items.[N].tag_type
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
  items.[N].tag_index
    string    用户标识，当限速模式为用户限速(cookie或header)时，需要传该参数。 
     - 选择cookie时，设置cookie字段名，即用户需要根据网站实际情况配置唯一可识别Web访问者的cookie中的某属性变量名。用户标识的cookie，不支持正则，必须完全匹配。例如：如果网站使用cookie中的某个字段name唯一标识用户，那么可以选取name字段来区分Web访问者。 
     - 选择header时，设置需要防护的自定义HTTP首部，即用户需要根据网站实际情况配置可识别Web访问者的HTTP首部。
  items.[N].tag_condition.category
    string    用户标识字段，其值固定为referer
  items.[N].tag_condition.contents.[N]
    array<string>    用户标识字段内容
  items.[N].limit_num
    integer    限制频率，单位为次，范围为1~2147483647
  items.[N].limit_period
    integer    限速周期，单位为秒，范围1~3600
  items.[N].unlock_num
    integer    放行频率，单位为次，范围为0~2147483647。只有当防护动作类型为dynamic_block时，才需要传该参数。
  items.[N].lock_time
    integer    阻断时间，单位为秒，范围为0~65535。当“防护动作”选择“阻断”时，可设置阻断后恢复正常访问页面的时间。
  items.[N].domain_aggregation
    boolean    是否开启域名聚合统计。
  items.[N].region_aggregation
    boolean    是否开启全局计数。
  items.[N].description
    string    规则描述
  items.[N].total_num
    integer    该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  items.[N].unaggregation
    boolean    该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  items.[N].aging_time
    integer    规则老化时间，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  items.[N].producer
    integer    规则创建对象，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  items.[N].timestamp
    integer    创建规则时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": {
        "category": "captcha"
      },
      "aging_time": 0,
      "conditions": [
        {
          "category": "url",
          "contents": [
            "/url"
          ],
          "logic_operation": "contain"
        }
      ],
      "description": "",
      "domain_aggregation": false,
      "id": "f88c5eabff9b4ff9ba6e7dd8e38128ba",
      "limit_num": 10,
      "limit_period": 60,
      "lock_time": 0,
      "mode": 1,
      "name": "test",
      "policyid": "d471eef691684f1c8d7784532fd8f4bd",
      "producer": 1,
      "region_aggregation": false,
      "status": 1,
      "tag_type": "ip",
      "timestamp": 1678873040603,
      "total_num": 0,
      "unaggregation": false
    }
  ],
  "total": 1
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
