# ListFrequencyControlRule

查询频率控制规则列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/waf/frequency-control-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名
```

## 请求示例

```bash
hcloud AAD ListFrequencyControlRule/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  items.[N].id
    string    id
  items.[N].producer
    integer    判断是否是智能cc生成的规则
  items.[N].name
    string    规则名称
  items.[N].url
    string    规则应用的url
  items.[N].limit_num
    string    限速频率，单位为次，范围为1~2147483647
  items.[N].limit_period
    string    限速周期，单位为秒，范围1~3600
  items.[N].lock_time
    string    阻断时间，单位为秒，范围为0~65535
  items.[N].tag_type
    string    限速模式：ip、cookie、header、other、policy、domain、url。
    源限速：ip：IP限速，根据IP区分单个Web访问者。cookie：用户限速，根据Cookie键值区分单个Web访问者。header：用户限速，根据Header区分单个Web访问者。other：根据Referer（自定义请求访问的来源）字段区分单个Web访问者。-目的限速：policy: 策略限速、domain: 域名限速、url: url限速
  items.[N].tag_index
    string    用户标识，当限速模式为用户限速(cookie或header)时
  items.[N].tag_condition.category
    string    防护动作
  items.[N].tag_condition.contents.[N]
    array<string>    字段内容
  items.[N].action.category
    string    动作类型：block:阻断,captcha:人机验证;log: 仅记录;dynamic_block:动态阻断
  items.[N].action.detail.response.content_type
    string    页面类型
  items.[N].action.detail.response.content
    string    页面内容
  items.[N].mode
    string    cc规则防护模式，0：标准(老版本)，只支持对域名的防护路径做限制。1：高级(新版本)，支持对路径、IP、Cookie、Header、Params字段做限制。修改CC规则时必须传mode
  items.[N].conditions.[N].category
    string    字段类型
    url：路径
    ip：IPv4
    ipv6：IPv6
    params：Params
    cookie：Cookie
    header：Header
    response_code：Response Code
  items.[N].conditions.[N].contents.[N]
    array<string>    条件列表逻辑匹配内容。
    当匹配逻辑为exist或not_exist时，contents必须为空，其他情况下contents必填且长度不超过2048
    当category为response_code时，contents状态码为200~599，正则为 ^(?:[2-5]\d{2})$
    当匹配逻辑包含"len"时，contents必须为0~65535的整数；当匹配逻辑包含"num"时，contents必须为0~512的整数
  items.[N].conditions.[N].index
    string    子字段
    当字段类型为ip或ipv6时，index必填且必须为：client-ip：客户端IP、x-forwarded-for：X-Forwarded-For、TCP连接IP: $remote_addr
    当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
    当匹配逻辑为num_greater、num_less、num_equal、num_not_equal时，子字段必须为空
    当子字段不为空时，最大长度不超过2048
  items.[N].conditions.[N].logic_operation
    string    条件列表匹配逻辑。
    如果字段类型category是url，匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 len_greater、 len_less、len_equal或者len_not_equal
    如果字段类型category是ip、ipv6或response_code，匹配逻辑可以为： equal、not_equal
    如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 len_greater、 len_less、len_equal、len_not_equal、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  items.[N].unlock_num
    integer    放行频率，单位为次，范围为0~2147483647
  items.[N].domain_aggregation
    boolean    域名聚合统计
  items.[N].region_aggregation
    boolean    全局计数
  items.[N].captcha_lock_time
    integer    锁定验证时间
  items.[N].grayscale_time
    boolean    是否灰度生效
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": {
        "category": "category",
        "detail": {
          "response": {
            "content": "content",
            "content_type": "content_type"
          }
        }
      },
      "captcha_lock_time": 0,
      "conditions": [
        {
          "category": "string",
          "contents": [
            "string"
          ],
          "index": "string",
          "logic_operation": "string"
        }
      ],
      "domain_aggregation": true,
      "grayscale_time": true,
      "id": "string",
      "limit_num": "string",
      "limit_period": "string",
      "lock_time": "string",
      "mode": "string",
      "name": "string",
      "producer": 0,
      "region_aggregation": true,
      "tag_condition": {
        "category": "category",
        "contents": "contents"
      },
      "tag_index": "string",
      "tag_type": "string",
      "unlock_num": 0,
      "url": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
