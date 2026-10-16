# ListEvent

查询攻击事件列表，该API暂时不支持查询全部防护事件，pagesize参数不可设为-1，由于性能原因，数据量越大消耗的内存越大，后端最多限制查询10000条数据，例如：自定义时间段内的数据超过了10000条，就无法查出page为101，pagesize为100之后的数据，需要调整时间区间，再进行查询

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/event`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    客户端IP所属地理位置展示语言，默认值为en-us
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn 中文
    - en-us 英文
    **默认取值：**
    en-us
  --actions
    optional    array<string>    query    **参数解释：**
    防护动作列表
    **约束限制：**
    不涉及
    **取值范围：**
    - block：拦截
    - pass：放行
    - log：仅记录
    - captcha：人机验证
    - cache：不匹配
    - mask：过滤
    - js_challenge：JS挑战
    - advanced_captcha：高级人机验证
    - abort_response：中断响应
    - desensitize：脱敏
    **默认取值：**
    不涉及
  --attacks
    optional    array<string>    query    **参数解释：**
    攻击类型
    **约束限制：**
    不涉及
    **取值范围：**
    - xss：XSS攻击 
    - botm：BOT攻击
    - webshell：网站木马 
    - vuln：其他漏洞攻击
    - sqli：sql注入攻击 
    - robot：恶意爬虫 
    - rfi：远程文件包含 
    - rce：远程代码执行
    - ptr：目录遍历
    - lfi：本地文件包含
    - antileakage：网站信息泄漏 
    - iprank：IP信誉库
    - custom_whiteblackip：IP黑白名单
    - custom_whiteip：白名单
    - custom_blackip：黑名单
    - custom_robot：扫描器爬虫
    - custom_geoip：地理访问控制
    - custom_idc_ip：IDC情报
    - custom_custom：精准防护 
    - cmdi：命令注入攻击 
    - cc：cc攻击 
    - antitamper：网页防篡改 
    - anticrawler：网站反爬虫  
    - third_bot_river：第三方反爬虫
    - antiscan_high_freq_scan：高频扫描封禁
    - antiscan_dir_traversal：目录遍历防护
    - illegal：非法请求
    - followed_action：攻击惩罚
    - advanced_bot：BOT管理
    - llm_prompt_injection：提示词注入攻击
    - llm_prompt_sensitive：提示词违规
    - llm_response_sensitive：响应违规
    **默认取值：**
    不涉及
  --domain
    optional    string    query    **参数解释：**
    域名，支持模糊查询
    **约束限制：**
    domain和ndomain不可同时查询，当两个都存在时以domain为准
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --domains
    optional    array<string>    query    **参数解释：**
    域名列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --from
    optional    integer    query    **参数解释：**
    起始时间(毫秒时间戳)，需要和to同时使用
    **约束限制：**
    from <= to
    **取值范围：**
    from ~ to 最大范围30天
    **默认取值：**
    不涉及
  --hosts
    optional    array<string>    query    **参数解释：**
    域名id列表，从获取防护网站列表（ListHost）接口获取域名id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ids
    optional    array<string>    query    **参数解释：**
    防护事件id列表，支持模糊查询
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --instances
    optional    array<string>    query    **参数解释：**
    引擎实例id列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ip_countries
    optional    array<string>    query    **参数解释：**
    客户端IP所属国家列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ip_regions
    optional    array<string>    query    **参数解释：**
    客户端IP所属省份列表，仅中国省份生效
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nactions
    optional    array<string>    query    **参数解释：**
    防护动作列表（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    - block：拦截
    - pass：放行
    - log：仅记录
    - captcha：人机验证
    - cache：不匹配
    - mask：过滤
    - js_challenge：JS挑战
    - advanced_captcha：高级人机验证
    - abort_response：中断响应
    - desensitize：脱敏
    **默认取值：**
    不涉及
  --nattacks
    optional    array<string>    query    **参数解释：**
    攻击类型（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    - xss：XSS攻击 
    - botm：BOT攻击
    - webshell：网站木马 
    - vuln：其他漏洞攻击
    - sqli：sql注入攻击 
    - robot：恶意爬虫 
    - rfi：远程文件包含 
    - rce：远程代码执行
    - ptr：目录遍历
    - lfi：本地文件包含
    - antileakage：网站信息泄漏 
    - iprank：IP信誉库
    - custom_whiteblackip：IP黑白名单
    - custom_whiteip：白名单
    - custom_blackip：黑名单
    - custom_robot：扫描器爬虫
    - custom_geoip：地理访问控制
    - custom_idc_ip：IDC情报
    - custom_custom：精准防护 
    - cmdi：命令注入攻击 
    - cc：cc攻击 
    - antitamper：网页防篡改 
    - anticrawler：网站反爬虫  
    - third_bot_river：第三方反爬虫
    - antiscan_high_freq_scan：高频扫描封禁
    - antiscan_dir_traversal：目录遍历防护
    - illegal：非法请求
    - followed_action：攻击惩罚
    - advanced_bot：BOT管理
    - llm_prompt_injection：提示词注入攻击
    - llm_prompt_sensitive：提示词违规
    - llm_response_sensitive：响应违规
    **默认取值：**
    不涉及
  --ndomain
    optional    string    query    **参数解释：**
    域名（排除搜索），支持模糊查询
    **约束限制：**
    domain和ndomain不可同时查询，当两个都存在时以domain为准
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nids
    optional    array<string>    query    **参数解释：**
    防护事件id列表（排除搜索），支持模糊查询
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nip_countries
    optional    array<string>    query    **参数解释：**
    客户端IP所属国家列表（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nip_regions
    optional    array<string>    query    **参数解释：**
    客户端IP所属身份列表（排除搜索），仅中国省份生效
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nrules
    optional    array<string>    query    **参数解释：**
    规则id列表（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nsips
    optional    array<string>    query    **参数解释：**
    客户端IP列表（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nurls
    optional    array<string>    query    **参数解释：**
    url列表（排除搜索）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    10
  --payload
    optional    string    query    **参数解释：**
    恶意负载（被WAF识别的攻击片段）：
    Web 基础防护(SQL注入、XSS、命令注入等)：被WAF识别的攻击片段
    CC 攻击：命中规则的请求次数
    精准防护、IP黑白名单、地理访问控制：空
    攻击惩罚：命中攻击惩罚的用户标识
    恶意爬虫：命中规则的 User-Agent 字段
    网页反爬虫：JS 脚本事件：js_verified（JS 脚本验证通过事件）和 js_challenge（发送 JS 验证内容事件）。如果请求验证失败则为空。
    网站信息泄露：敏感信息过滤为过滤类型，既电话号码,电子邮箱,身份证号；响应码拦截则为拦截的响应码值。
    BOT攻击：命中规则的User-Agent等异常请求特征，或AI行为检测结果的评分细节
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --query_mode
    optional    string    query    **参数解释：**
    查询模式，仅影响参数sip、url
    **约束限制：**
    不涉及
    **取值范围：**
    - equal 精确查询
    - include 模糊查询
    **默认取值：**
    include
  --recent
    optional    string    query    **参数解释：**
    查询日志的时间范围，recent参数与from、to必须使用其中一个。当同时使用recent参数与from、to时，以recent参数为准
    **约束限制：**
    不涉及
    **取值范围：**
     - yesterday：昨天
     - today：今天
     - 3days：近3天 
     - 1week：近7天 
     - 1month：近30天 
    **默认取值：**
    不涉及
  --response_codes
    optional    array<string>    query    **参数解释：**
    响应码列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules
    optional    array<string>    query    **参数解释：**
    规则id列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sip
    optional    string    query    **参数解释：**
    客户端IP，当query_mode为"equal"时为精确查询，否则模糊查询
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sips
    optional    array<string>    query    **参数解释：**
    客户端IP列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sort_direction
    optional    string    query    **参数解释：**
    排序方向
    **约束限制：**
    不涉及
    **取值范围：**
    - desc 降序
    - asc 升序
    **默认取值：**
    desc
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，默认attack_time，选择其他字段时，会按照指定字段和attack_time共同排序
    **约束限制：**
    不涉及
    **取值范围：**
    - attack_time 攻击时间
    - sort_ip 客户端IP
    - host 域名
    - geo_str 地理位置
    - component 应用组件
    - rule 规则ID
    - attack 事件类型（攻击类型）
    **默认取值：**
    attack_time
  --to
    optional    integer    query    **参数解释：**
    结束时间(毫秒时间戳)，需要和from同时使用
    **约束限制：**
    from ~ to 最大范围30天
    **取值范围：**
    不能超过当天的结束时间
    **默认取值：**
    不涉及
  --url
    optional    string    query    **参数解释：**
    URL，当query_mode为"equal"时为精确查询，否则模糊查询
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --urls
    optional    array<string>    query    **参数解释：**
    url列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "actions": [
      "value1"
    ],
    "attacks": [
      "value1"
    ],
    "domain": "value",
    "domains": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "from": 1,
    "hosts": [
      "value1"
    ],
    "ids": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "ip_countries": [
      "value1"
    ],
    "ip_regions": [
      "value1"
    ],
    "nactions": [
      "value1"
    ],
    "nattacks": [
      "value1"
    ],
    "ndomain": "value",
    "nids": [
      "value1"
    ],
    "nip_countries": [
      "value1"
    ],
    "nip_regions": [
      "value1"
    ],
    "nrules": [
      "value1"
    ],
    "nsips": [
      "value1"
    ],
    "nurls": [
      "value1"
    ],
    "page": 1,
    "pagesize": 1,
    "payload": "value",
    "query_mode": "value",
    "recent": "value",
    "response_codes": [
      "value1"
    ],
    "rules": [
      "value1"
    ],
    "sip": "value",
    "sips": [
      "value1"
    ],
    "sort_direction": "value",
    "sort_key": "value",
    "to": 1,
    "url": "value",
    "urls": [
      "value1"
    ]
  }
}
```

```bash
hcloud WAF ListEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    攻击事件数量
  items.[N].id
    string    事件id
  items.[N].time
    integer    攻击发生时的时间戳(毫秒)
  items.[N].policyid
    string    策略id
  items.[N].sip
    string    源ip，Web访问者的IP地址（攻击者IP地址）
  items.[N].host
    string    域名
  items.[N].url
    string    攻击的url链接
  items.[N].attack
    string    攻击类型: 
     - vuln：其它攻击类型 
     - sqli： sql注入攻击 
     - lfi： 本地文件包含
     - cmdi：命令注入攻击 
     - xss：XSS攻击 
     - robot：恶意爬虫 
     - rfi：远程文件包含 
     - custom_custom：精准防护 
     - webshell：网站木马 
     - custom_whiteblackip：黑白名单拦截 
     - custom_geoip：地理访问控制拦截 
     - antitamper：防篡改 
     - anticrawler：反爬虫  
     - leakage：网站信息防泄露 
     - illegal：非法请求 
     - antiscan_high_freq_scan：高频扫描封禁 
     - antiscan_dir_traversal：目录遍历防护
  items.[N].rule
    string    命中的规则id
  items.[N].payload
    string    恶意负载：
    Web 基础防护(SQL注入、XSS、命令注入等)：被WAF识别的攻击片段
    CC 攻击：命中规则的请求次数
    精准防护、IP黑白名单、地理访问控制：空
    攻击惩罚：命中攻击惩罚的用户标识
    恶意爬虫：命中规则的 User-Agent 字段
    网页反爬虫：JS 脚本事件：js_verified（JS 脚本验证通过事件）和 js_challenge（发送 JS 验证内容事件）。如果请求验证失败则为空。
    网站信息泄露：敏感信息过滤为过滤类型，既电话号码,电子邮箱,身份证号；响应码拦截则为拦截的响应码值。
    BOT攻击：命中规则的User-Agent等异常请求特征，或AI行为检测结果的评分细节
  items.[N].payload_location
    string    恶意载荷位置
  items.[N].action
    string    防护动作
  items.[N].request_line
    string    请求方法和路径
  items.[N].headers
    object    http请求header
  items.[N].cookie
    string    请求cookie
  items.[N].status
    string    响应码状态
  items.[N].process_time
    integer    处理时长
  items.[N].region
    string    地理位置
  items.[N].host_id
    string    域名id
  items.[N].response_time
    integer    响应时长
  items.[N].response_size
    integer    响应体大小
  items.[N].response_body
    string    响应体
  items.[N].request_body
    string    请求体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": "block",
      "attack": "lfi",
      "cookie": "HWWAFSESID=2a1d773f9199d40a53; HWWAFSESTIME=1650525961805",
      "headers": {
        "accept": "*/*",
        "accept-encoding": "gzip",
        "accept-language": "en",
        "host": "x.x.x.x",
        "lb-id": "2f5f15ce-08f4-4df0-9899-ec0cc1fcdc52",
        "ls-id": "xxxxx-xxxxx-xxxx-xxxx-9c302cb7c54a",
        "user-agent": "Mozilla/5.0 (Windows NT 5.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/35.0.2309.372 Safari/537.36"
      },
      "host": "x.x.x.x:xxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_id": "6fbe595e7b874dbbb1505da3e8579b54",
      "id": "04-0000-0000-0000-21120220421152601-2f7a5ceb",
      "payload": " file=../../../../../../../../../../etc/passwd",
      "payload_location": "params",
      "policyid": "25f1d179896e4e3d87ceac0598f48d00",
      "process_time": 2,
      "request_body": "{}",
      "request_line": "GET /osclass/oc-admin/index.php?page=appearance\u0026action=render\u0026file=../../../../../../../../../../etc/passwd",
      "response_body": "",
      "response_size": 3318,
      "response_time": 0,
      "rule": "040002",
      "sip": "x.x.x.x",
      "status": "418",
      "time": 1650525961000,
      "url": "/osclass/oc-admin/index.php"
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
