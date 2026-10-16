# BatchCreateIgnoreRule

选中多个策略为这些策略批量添加全局白名单规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/ignore`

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
    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --conditions.[N].category
    required    string    body    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
    - url: 路径
    - custom_geoip: 客户端IP所属的地理位置
    - robot: 已知特征爬虫
    - user-agent: User Agent
    - ip: IPv4
    - ipv6: IPv6
    - params: Params
    - cookie: Cookie
    - referer: Referer
    - header: Header
    - method: Method
    - request_line: Request Line
    - request: Request
    - protocol: Protocol
    - request_body: Request Body
    
    **默认取值：**
    不涉及
  --conditions.[N].logic_operation
    required    string    body    **参数解释：**
    匹配逻辑
    **约束限制：**
    匹配逻辑根据字段类型变化
    **取值范围：**
    - url/user-agent/referer: 
      - contain_any: 包含任意一个
      - not_contain_all: 不包含全部
      - equal_any: 等于任意一个
      - not_equal_all: 不等于全部
      - prefix_any: 前缀匹配任意一个
      - not_prefix_all: 前缀不匹配全部
      - suffix_any: 后缀匹配任意一个
      - not_suffix_all: 后缀不匹配全部
      - contain: 包含
      - not_contain: 不包含
      - equal: 等于
      - not_equal: 不等于
      - prefix: 前缀匹配
      - not_prefix: 前缀不匹配
      - suffix: 后缀匹配
      - not_suffix: 后缀不匹配
      - len_equal: 长度等于
      - len_not_equal: 长度不等于
      - len_greater: 长度大于
      - len_less: 长度小于
      - len_greater_equal: 长度大于等于
      - len_less_equal: 长度小于等于
      - regular_match: 正则匹配
      - regular_not_match: 正则不匹配
    - custom_geoip: 
      - belong: 属于
      - not_belong: 不属于
    - robot: 
      - match: 匹配
      - not_match: 不匹配
    - ip/ipv6:
      - equal_any: 等于任意一个
      - not_equal_all: 不等于全部
      - equal: 等于
      - not_equal: 不等于
    - params/cookie/header:
      - contain_any: 包含任意一个
      - not_contain_all: 不包含全部
      - equal_any: 等于任意一个
      - not_equal_all: 不等于全部
      - prefix_any: 前缀匹配任意一个
      - not_prefix_all: 前缀不匹配全部
      - suffix_any: 后缀匹配任意一个
      - not_suffix_all: 后缀不匹配全部
      - contain: 包含
      - not_contain: 不包含
      - equal: 等于
      - not_equal: 不等于
      - prefix: 前缀匹配
      - not_prefix: 前缀不匹配
      - suffix: 后缀匹配
      - not_suffix: 后缀不匹配
      - len_equal: 长度等于
      - len_not_equal: 长度不等于
      - len_greater: 长度大于
      - len_less: 长度小于
      - len_greater_equal: 长度大于等于
      - len_less_equal: 长度小于等于
      - num_equal: 数字等于
      - num_not_equal: 数字不等于
      - num_greater: 数字大于
      - num_less: 数字小于
      - exist: 存在
      - not_exist: 不存在
      - regular_match: 正则匹配
      - regular_not_match: 正则不匹配
    - method/protocol:
      - equal: 等于
      - not_equal: 不等于
    - request_line:
      - len_equal: 长度等于
      - len_not_equal: 长度不等于
      - len_greater: 长度大于
      - len_less: 长度小于
      - len_greater_equal: 长度大于等于
      - len_less_equal: 长度小于等于
    - request:
      - len_equal: 长度等于
      - len_not_equal: 长度不等于
      - len_greater: 长度大于
      - len_less: 长度小于
      - len_greater_equal: 长度大于等于
      - len_less_equal: 长度小于等于
      - regular_match: 正则匹配
      - regular_not_match: 正则不匹配
    - request_body:
      - contain: 包含
      - contain_any: 包含任意一个
      - not_contain: 不包含
      - not_contain_all: 不包含全部
      - regular_match: 正则匹配
      - regular_not_match: 正则不匹配
    
    **默认取值：**
    不涉及
  --domain.[N]
    required    array<string>    body    防护域名或防护网站，数组长度为0时，代表规则对全部域名或防护网站生效。当防护域名的接入模式为云模式-ELB接入时，该参数需以<域名>:\<id\>格式填写（如www.example.com:b061fb5b-8ea0-4357-b0f4-cb6178ab378a），若域名绑定的负载均衡器（ELB）下所有监听器都接入WAF防护，填入的id为负载均衡器（ELB）id，否则填入的id为指定监听器id；可通过ShowPremiumHost接口查询与该域名绑定的ELB实例id，在帮助中心-ELB服务-API文档下查询监听器id
  --mode
    required    integer    body    固定值为1,代表v2版本误报屏蔽规则，v1版本仅用于兼容旧版本，不支持创建
  --policy_ids.[N]
    required    array<string>    body    **参数解释：**
    添加规则的策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不能为空
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rule
    required    string    body    **参数解释：**
    需要屏蔽的规则
    **约束限制：**
    参数值根据"不检测模块"变化
    **取值范围：**
    不检测模块:
    - 所有模块: bypass
    - Web基础防护模块按照规则类型划分:
      - ID: 内置规则id，通过ListWebBasicProtectionRules接口获取ID，多个id以分号;分隔，比如："000000;111111"
      - 类别: 多个类型以分号;分隔，比如："xss;webshell"
        - xss：XSS攻击
        - webshell：网站木马
        - vuln：其他类型攻击
        - sqli：SQL注入攻击
        - robot：恶意爬虫
        - rfi：远程文件包含
        - lfi：本地文件包含
        - cmdi：命令注入攻击
      - 所有内置规则
    - 非法请求: illegal
    **默认取值：**
    不涉及
  --advanced.contents.[N]
    optional    array<string>    body    指定字段类型的子字段，默认值为“全部”
  --advanced.index
    optional    string    body    字段类型，支持的字段类型有：Params、Cookie、Header、Body、Multipart。 
     - 当选择“Params”、“Cookie”或者“Header”字段时，可以配置“全部”或根据需求配置子字段 
     - 当选择“Body”或“Multipart”字段时，可以配置“全部”
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    **参数解释：**
    需要检查所有子字段或检查任意子字段时传此参数
    **约束限制：**
    仅当category为params/cookie/header时支持
    **取值范围：**
    - 1：所有子字段
    - 2：任意子字段
    
    **默认取值：**
    不涉及
  --conditions.[N].contents.[N]
    optional    array<string>    body    **参数解释：**
    条件列表逻辑匹配内容
    **约束限制：**
    当logic_operation参数不以any或者all结尾时，需要传该参数
    **取值范围：**
    匹配内容字符串长度范围：[1, 4096]
    内容格式根据参数category和logic_operation变化：
    - logic_operation为数值比较类型：纯数字
    - url: URL格式；仅支持单个匹配内容
    - custom_geoip: 客户端IP所属国家或省份，多个位置以|分隔，比如："BJ|SH"
    - robot: 已知特征爬虫列表，可选择多个
      - crawler_engine：搜索引擎
      - crawler_scanner：扫描器
      - crawler_script：脚本工具
      - crawler_other：其他爬虫
    - ip: IPv4
    - ipv6: IPv6
    - referer: 例如：http://test.com
    - params：不包含&
    - user-agent/cookie/header/request_body: 无限制
    - method: HTTP协议支持的method，字母大写
    - protocol: 
      - http
      - https
    
    **默认取值：**
    不涉及
  --conditions.[N].index
    optional    string    body    **参数解释：**
    子字段
    **约束限制：**
    随字段类型变化
    **取值范围：**
    - custom_geoip: 
      - v4：ipv4
      - v6：ipv6
      - any：ipv4或ipv6
    - ip/ipv6: 
      - null：客户端IP
      - x-forwarded-for：请求header中X-Forwarded-For记录的IP
      - $remote_addr：TCP连接IP
      - $remote_sockaddr：3层源IP
    - params/cookie/header：
      - check_all_indexes_logic为null： 可自定义子字段名称
      - check_all_indexes_logic不为null：必须为null
    - 其他字段类型：不支持，默认为null
    
    **默认取值：**
    不涉及
  --conditions.[N].value_list_id
    optional    string    body    **参数解释：**
    引用表ID
    **约束限制：**
    当logic_operation参数以any或者all结尾时，需要传该参数；引用表类型要与category类型保持一致
    **取值范围：**
    通过ListValueList接口获取引用表ID
    
    **默认取值：**
    不涉及
  --description
    optional    string    body    屏蔽规则描述
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateIgnoreRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateIgnoreRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "advanced": {
      "contents": [
        {}
      ],
      "index": "value"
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
        "value_list_id": "value"
      }
    ],
    "description": "value",
    "domain": [
      {}
    ],
    "mode": 1,
    "policy_ids": [
      {}
    ],
    "rule": "value"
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
hcloud WAF BatchCreateIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  policyid
    string    策略id
  timestamp
    integer    创建规则的时间戳
  description
    string    规则描述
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
  rule
    string    被屏蔽检测的规则类型或规则ID
  mode
    integer    版本号固定值为1,代表v2版本误报屏蔽规则，v1版本仅支持兼容旧版本，不支持创建
  conditions.[N].category
    string    字段类型，可选值有ip、url、params、cookie、header
  conditions.[N].contents.[N]
    array<string>    内容,数组长度限制为1，内容格式根据字段类型变化，例如，字段类型为ip时，contents内容格式需为ip地址或ip地址段；字段类型为url时，contents内容格式需为标准url格式；字段类型为params、cookie、header时，内容的格式不做限制
  conditions.[N].logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  conditions.[N].check_all_indexes_logic
    integer    字段类型为url或ip时不存在check_all_indexes_logic字段，其它情况下（1：检查所有子字段，2：检查任意子字段，null：使用自定义子字段）
  conditions.[N].index
    string    字段类型为ip且子字段为客户端ip时，不存在index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for，字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  multiCondition
    boolean    附加条件
  producer
    integer    引用表来源，1代表用户创建，其它值代表modulleX自动生成
  advanced.index
    string    字段类型，支持的字段类型有：Params、Cookie、Header、Body、Multipart。 
     - 当选择“Params”、“Cookie”或者“Header”字段时，可以配置“全部”或根据需求配置子字段 
     - 当选择“Body”或“Multipart”字段时，可以配置“全部”
  advanced.contents.[N]
    array<string>    指定字段类型的子字段，默认值为“全部”
  domain.[N]
    array<string>    防护域名或防护网站
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "advanced": {
    "contents": [
      "sss"
    ],
    "index": "params"
  },
  "conditions": [
    {
      "category": "url",
      "contents": [
        "dd"
      ],
      "logic_operation": "contain"
    }
  ],
  "description": "ss",
  "domain": [
    "www.aaa.com"
  ],
  "mode": 1,
  "multiCondition": false,
  "producer": 1,
  "rule": 1618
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
