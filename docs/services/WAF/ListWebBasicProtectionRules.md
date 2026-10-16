# ListWebBasicProtectionRules

查询web基础防护内置规则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/basic-protection/default-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    语言，默认值为zh-cn。zh-cn（中文）/en-us（英文）。
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn：中文
    - en-us：英文
    **默认取值：**
    zh-cn
  --application_type_names
    optional    string    query    **参数解释：**
    应用类型，可通过ConfirmApplicationTypes接口获取支持的应用类型
    **约束限制：**
    不涉及
    **取值范围：**
    请参见ConfirmApplicationTypes接口
    **默认取值：**
    不涉及
  --cve_number
    optional    string    query    **参数解释：**
    CVE编号
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    query    **参数解释：**
    规则描述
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
  --from
    optional    integer    query    **参数解释：**
    起始时间（13位毫秒时间戳），需要和to同时使用。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --id
    optional    string    query    **参数解释：**
    规则ID，规则的唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    长度为6个字符
    **默认取值：**
    不涉及
  --level
    optional    integer    query    **参数解释：**
    规则集的防护严格程度。规则集（宽松）下对业务的误报率降低，但漏报率可能会增高；而规则集（严格）下对业务的误报率可能会增高，但漏报率降低。
    **约束限制：**
    不涉及
    **取值范围：**
    - 1：宽松
    - 2：中等
    - 3：严格
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    分页查询的单页返回数量，控制每次请求返回的记录条数。
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 1000]
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始位置，表示从第几条记录开始返回
    **约束限制：**
    不涉及
    **取值范围：**
    [0,2147483645]
    **默认取值：**
    0
  --protection_type_names
    optional    string    query    **参数解释：**
    防护类型
    **约束限制：**
    不涉及
    **取值范围：**
    - vuln：其他
    - xss：跨站脚本
    - cmdi：命令注入
    - lfi：本地文件包含
    - rfi：远程文件包含
    - webshell：网站木马
    - robot：恶意爬虫
    - sqli：SQL注入
    **默认取值：**
    不涉及
  --risk_level
    optional    integer    query    **参数解释：**
    危险等级
    **约束限制：**
    不涉及
    **取值范围：**
    - 1：高危
    - 2：中危
    - 3：低危
    **默认取值：**
    不涉及
  --to
    optional    integer    query    **参数解释：**
    结束时间（13位毫秒时间戳），需要和from同时使用。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListWebBasicProtectionRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListWebBasicProtectionRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_type_names": "value",
    "cve_number": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "id": "value",
    "level": 1,
    "limit": 1,
    "offset": 1,
    "protection_type_names": "value",
    "risk_level": 1,
    "to": 1
  }
}
```

```bash
hcloud WAF ListWebBasicProtectionRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    该策略下web基础防护内置规则数量
  items.[N].id
    string    **参数解释：**
    规则的ID，规则的唯一标识
    **取值范围：**
    不涉及
  items.[N].description
    string    **参数解释：**
    规则描述
    **取值范围：**
    不涉及
  items.[N].cve_number
    string    **参数解释：**
    CVE编号
    **取值范围：**
    不涉及
  items.[N].risk_level
    integer    **参数解释：**
    危险等级
    - 1：高危
    - 2：中危
    - 3：低危
    **取值范围：**
    - 1
    - 2
    - 3
  items.[N].application_type
    string    **参数解释：**
    应用类型
    **取值范围：**
    不涉及
  items.[N].protection_type
    string    **参数解释：**
    防护类型
    **取值范围：**
    不涉及
  items.[N].effective_time
    integer    **参数解释：**
    生效时间
    **取值范围：**
    不涉及
  items.[N].create_time
    integer    **参数解释：**
    创建时间
    **取值范围：**
    不涉及
  items.[N].update_time
    integer    **参数解释：**
    更新时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "application_type": null,
      "create_time": 1618539073821,
      "cve_number": null,
      "description": "利用nmap的命令注入攻击",
      "effective_time": 0,
      "id": 12298,
      "protection_type": "cmdi",
      "risk_level": 1,
      "update_time": 1749738600000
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
