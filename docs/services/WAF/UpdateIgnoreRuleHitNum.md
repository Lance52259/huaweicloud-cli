# UpdateIgnoreRuleHitNum

全局白名单(原误报屏蔽)防护规则的命中次数清零

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/policy/{{policy_id}}/ignore/{{rule_id}}/recount`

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
  --rule_id
    required    string    path    **参数解释：**
    误报屏蔽规则id，您可以通过查询误报屏蔽规则列表（ListIgnoreRule）接口的响应体中的id字段获取规则id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
```

## 请求示例

```bash
hcloud WAF UpdateIgnoreRuleHitNum --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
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
  url
    string    误报规则屏蔽路径，仅在mode为0的状态下有该字段
  rule
    string    被屏蔽检测的规则类型或规则ID
  mode
    integer    版本号，0代表v1旧版本，1代表v2新版本；mode为0时，不存在conditions字段，存在url和url_logic字段；mode为1时，不存在url和url_logic字段，存在conditions字段
  url_logic
    string    url匹配逻辑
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
  advanced.index
    string    字段类型，支持的字段类型有：Params、Cookie、Header、Body、Multipart。 
     - 当选择“Params”、“Cookie”或者“Header”字段时，可以配置“全部”或根据需求配置子字段 
     - 当选择“Body”或“Multipart”字段时，可以配置“全部”
  advanced.contents.[N]
    array<string>    指定字段类型的子字段，默认值为“全部”
  domain.[N]
    array<string>    防护域名或防护网站
  update_time
    integer    规则的最后更新时间
  clear_time
    integer    命中次数手动清零时间
  hit_num
    integer    规则的命中次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "advanced": {
    "contents": [],
    "index": "params"
  },
  "conditions": [
    {
      "category": "url",
      "contents": [
        "/test"
      ],
      "logic_operation": "contain"
    }
  ],
  "description": "",
  "domain": [],
  "id": "16e81d9a9e0244359204d7f00326ee4f",
  "mode": 1,
  "policyid": "0681f69f94ac408e9688373e45a61fdb",
  "rule": "webshell;vuln",
  "status": 1,
  "timestamp": 1679106005786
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
