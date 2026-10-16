# ShowWebProtectionRule

根据Id查询Web防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/web-protection-rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    语言类型
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn 中文
    - en-us 英文
    **默认取值：**
    zh-cn
  --rule_id
    required    string    path    **参数解释：**
    基础防护规则id，通过查询内置规则集列表（ListWebBasicProtectionRules）接口获取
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
hcloud WAF ShowWebProtectionRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    规则id，唯一标识一条Web防护规则
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  cve_number
    string    **参数解释：**
    关联的CVE编号，对应规则防护的漏洞的CVE标准编号（如CVE-2021-41773）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  risk_level
    integer    **参数解释：**
    危险等级
    - 1：高危
    - 2：中危
    - 3：低危
    **取值范围：**
    - 1
    - 2
    - 3
  application_type
    string    **参数解释：**
    应用类型，指定规则适用的应用场景（如Web应用、API接口）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  protection_type
    string    **参数解释：**
    防护类型，区分规则的防护类别（如SQL注入防护、XSS防护、命令注入防护）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    描述，对Web防护规则的功能、适用场景等补充说明
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  create_time
    integer    **参数解释：**
    规则上线时间，Web防护规则正式启用的时间（时间戳格式）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  update_time
    integer    **参数解释：**
    规则更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  effective_time
    integer    **参数解释：**
    新增规则的生效时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_type": "fastjson",
  "create_time": 1728956928000,
  "cve_number": "NULL",
  "description": "Fastjson\u003c1.2.60远程拒绝服务漏洞",
  "effective_time": 0,
  "id": "000000",
  "protection_type": "vuln",
  "risk_level": 1,
  "update_time": 1782391352784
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
