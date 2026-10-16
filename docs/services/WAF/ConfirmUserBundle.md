# ConfirmUserBundle

获取用户购买的WAF规格信息

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/bundle`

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
```

## 请求示例

```bash
hcloud WAF ConfirmUserBundle --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    integer    **参数解释：**
    云模式套餐类型
    **取值范围：**
    - -2：冻结
    - -1：无
    - 2：云模式 标准版（包周期）
    - 3：云模式 专业版（包周期）
    - 4：云模式 企业版（包周期）
    - 7：云模式 入门版（包周期）
    - 22：云模式（按需计费）
  name
    string    **参数解释：**
    云模式套餐名称
    **取值范围：**
    - None：无
    - Basic：云模式 入门版（包周期）
    - Professional：云模式 标准版（包周期）
    - Enterprise：云模式 专业版（包周期）
    - Ultimate: 云模式 企业版（包周期）
    - cloud.waf.postpaid：云模式（按需计费）
  host
    object    **参数解释：**
    云模式支持的域名配额相关信息
    **取值范围：**
    不涉及
  premium_type
    integer    **参数解释：**
    独享套餐类型
    **取值范围：**
    - -2：冻结
    - -1：无
    - 12：独享模式 版本规格为WI-100
    - 13：独享模式 版本规格为WI-500
  premium_name
    string    **参数解释：**
    独享模式套餐名称
    **取值范围：**
    - None：无
    - Instance.professional：独享模式 版本规格为WI-100
    - Instance.enterprise：独享模式 版本规格为WI-500
  premium_host
    object    **参数解释：**
    独享支持的域名配额相关信息
    **取值范围：**
    不涉及
  options
    object    **参数解释：**
    支持的策略相关信息
    **取值范围：**
    不涉及
  rule
    object    **参数解释：**
    支持的规则配额相关信息
    **取值范围：**
    不涉及
  upgrade
    object    **参数解释：**
    不同版本支持的规则信息
    **取值范围：**
    不涉及
  feature
    object    **参数解释：**
    支持的特性
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "feature": {
    "api_integration": false,
    "https_decryption": true,
    "log_analysis": true,
    "threat_intelligence": true
  },
  "host": {
    "available_quota": 38,
    "expire_time": 1749609600000,
    "total_quota": 50,
    "used_quota": 12
  },
  "name": "Professional",
  "options": {
    "bot_manager": true,
    "cc_defense": true,
    "data_leakage_prevention": false,
    "web_protection": true
  },
  "premium_host": {
    "available_quota": 0,
    "total_quota": 0,
    "used_quota": 0
  },
  "premium_name": "None",
  "premium_type": -1,
  "rule": {
    "custom_rule_quota": 100,
    "used_custom_rule": 35,
    "used_white_black_ip_rule": 18,
    "white_black_ip_rule_quota": 50
  },
  "type": 3,
  "upgrade": {
    "basic_support_rules": [
      "SQL注入防护",
      "XSS防护",
      "路径穿越防护"
    ],
    "enterprise_support_rules": [
      "全量规则集",
      "AI异常检测",
      "定制化漏洞防护"
    ],
    "professional_support_rules": [
      "基础规则集",
      "命令注入防护",
      "敏感文件访问防护"
    ]
  }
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
