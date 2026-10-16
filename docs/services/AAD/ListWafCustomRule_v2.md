# ListWafCustomRule

查询精准防护规则

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/waf/custom-rule`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名
  --overseas_type
    required    integer    query    防护区域，0-大陆，1-海外
```

## 请求示例

```bash
hcloud AAD ListWafCustomRule/v2 --cli-profile=profileName --domain_name=value --overseas_type=1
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
  items.[N].name
    string    name
  items.[N].time
    boolean    精准防护规则生效时间。true-自定义生效时间，false-立即生效
  items.[N].start
    integer    精准防护规则生效的起始时间戳（秒）
  items.[N].terminal
    integer    精准防护规则生效的终止时间戳（秒）
  items.[N].priority
    integer    执行该规则的优先级，值越小，优先级越高。取值范围：0到1000。
  items.[N].conditions.[N].category
    string    字段类型
    枚举值：
    url：路径
    ip：IPv4
    user-agent: User Agent
    method: Method
    referer: Referer
    params：Params
    cookie：Cookie
    header：Header
    request_line: Request Line
    request: Request
  items.[N].conditions.[N].index
    string    子字段
    - 当字段类型为url，user-agent、refer、request_line、method、request时，不需要传index参数
    - 当字段类型为ip或ipv6时，index必填且必须为以下值：
       client-ip：客户端IP
       x-forwarded-for：X-Forwarded-For
       TCP连接IP: $remote_addr
    - 当字段类型（category）选择“params”、“cookie”、“header”时，请根据实际需求配置子字段且该参数必填。
    - 当匹配逻辑为num_greater、num_less、num_equal、num_not_equal时，子字段必须为空
    - 当子字段不为空时，最大长度不超过2048
  items.[N].conditions.[N].logic_operation
    string    条件列表匹配逻辑。
    如果字段类型category是url、user-agent或者referer， 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 len_greater、 len_less、len_equal或者len_not_equal
    如果字段类型category是ip、ipv6或method，匹配逻辑可以为： equal、not_equal
    如果字段类型category是request_line或者request, 匹配逻辑可以为： len_greater、len_less、len_equal或者len_not_equal
    如果字段类型category是params、cookie或者header, 匹配逻辑可以为：contain、 not_contain、 equal、 not_equal、 prefix、 not_prefix、 suffix、 not_suffix、 len_greater、 len_less、len_equal、len_not_equal、num_greater、num_less、num_equal、num_not_equal、exist或者not_exist
  items.[N].conditions.[N].contents.[N]
    array<string>    条件列表逻辑匹配内容。
    - 当匹配逻辑为exist或not_exist时，contents必须为空，其他情况下contents必填且长度不超过2048
    - 当匹配逻辑包含"len"时，contents必须为0~65535的整数；当匹配逻辑包含"num"时，contents必须为0~512的整数
    - 当category为method时, contents必须是1-64位大写字母
  items.[N].action.category
    string    防护动作。
    “block”：拦截。
    “pass”：放行。
    “log”：仅记录
  items.[N].domain_name
    string    域名
  items.[N].overseas_type
    integer    防护区域，0-大陆，1-海外
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": {
        "category": "block"
      },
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
      "domain_name": "string",
      "id": "string",
      "name": "string",
      "overseas_type": 0,
      "priority": 0,
      "start": 0,
      "terminal": 0,
      "time": true
    }
  ],
  "total": 33
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
