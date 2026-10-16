# ConfirmPolicyAntileakageMap

查询敏感信息选项的详细信息

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/tag/antileakage/map`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lang
    required    string    query    **参数解释：**
     语言类型
     **约束限制：**
     不涉及
     **取值范围：**
     - cn 中文
     - en 英文
     **默认取值：**
     cn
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
hcloud WAF ConfirmPolicyAntileakageMap --cli-profile=profileName --project_id=value --lang=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  leakagemap.sensitive.[N]
    array<string>    **参数解释：**
    敏感信息的内容类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  leakagemap.code.[N]
    array<string>    **参数解释：**
    敏感信息的返回码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.code
    string    **参数解释：**
    响应码拦截，用于捕获和处理特定HTTP响应码的机制
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.id_card
    string    **参数解释：**
    身份证号，用于识别个人身份的唯一编码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.sensitive
    string    **参数解释：**
    敏感信息过滤，用于检测和处理敏感信息的模块
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.phone
    string    **参数解释：**
    电话号码，用于联系的数字编码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.responseCode
    string    **参数解释：**
    选项涉及的各种响应码，示例值400，401,404
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.email
    string    **参数解释：**
    电子邮箱，用于电子通信的地址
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
  "leakagemap": {
    "code": [
      "400",
      "401",
      "402",
      "403",
      "404",
      "405",
      "500",
      "501",
      "502",
      "503",
      "504",
      "507"
    ],
    "sensitive": [
      "id_card",
      "phone",
      "email"
    ]
  },
  "locale": {
    "code": "响应码拦截",
    "email": "电子邮箱",
    "id_card": "身份证号",
    "phone": "电话号码",
    "sensitive": "敏感信息过滤"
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
