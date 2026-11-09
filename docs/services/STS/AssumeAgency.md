# AssumeAgency

通过委托或者信任委托获取临时安全凭证，临时安全凭证可用于对云资源发起访问。

- 云服务：STS（STS）
- 接口版本：v1
- 请求方式：`POST /v5/agencies/assume`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    **参数解释**：
    临时安全凭证的security_token字段。
    
    **约束限制**：
    通过临时安全凭证调用接口时，需要提供“X-Security-Token”Http头。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --agency_session_name
    required    string    body    **参数解释**：
    委托会话的会话名。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为2到128个字符，只允许大小写字母、数字、"_"、"+"、"="、","、"."、"@"、"-"。
    
    **默认取值**：
    不涉及。
  --agency_urn
    required    string    body    **参数解释**：
    目标委托的URN，在IAM控制台的「委托」页面中获取。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度最多为1500个字符。格式为5段，用":"分隔，各段允许大小写字母、数字、"+"、"/"、"="、"-"、"_"（第2段还额外允许 "*"），长度限制为：第1段至少1位，第2段0~255位，第3段1~64位，第4段1~64位，第5段至少1位（任意字符）。
    
    **默认取值**：
    不涉及。
  --duration_seconds
    optional    integer    body    **参数解释**：
    获得的临时安全凭证的有效时间（单位：秒）。
    
    **约束限制**：
    请注意，该时间需要小于委托本身设置的最大会话持续时间（在IAM控制台「委托」页面中获取），同时在携带X-Security-Token的Header头时该时间不能超过3600秒。
    
    **取值范围**：
    取值范围为[900,43200]。
    
    **默认取值**：
    默认值为3600。
  --external_id
    optional    string    body    **参数解释**：
    外部ID，防止混淆代理人问题。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为2到1224个字符，只允许大小写字母、数字、"_"、"+"、"="、","、"."、"@"、":"、"/"、"-"。
    
    **默认取值**：
    不涉及。
  --policy
    optional    string    body    **参数解释**：
    自定义策略，用于进一步限制临时安全凭证的权限范围。
    
    **约束限制**：
    本次会话获得的临时安全凭证的权限范围不会超过该自定义策略指定的权限。
    
    **取值范围**：
    长度为2到4096个字符。
    
    **默认取值**：
    不涉及。
  --policy_ids.[N]
    optional    array<string>    body    **参数解释**：
    预置策略。
    
    **约束限制**：
    限制本次会话获得的临时安全凭证的权限范围不会超过该预置策略指定的权限。
    长度为1到64个字符，只允许大小写字母、数字、"_"、"-"，且至少包含一个字符。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --provided_contexts.[N].context_assertion
    optional    string    body    **参数解释**：
    经过签名和加密的可信上下文断言。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --provided_contexts.[N].context_provider_urn
    optional    string    body    **参数解释**：
    生成可信上下文断言的提供者的URN。
    
    **约束限制**：
    长度最多为1500个字符。格式为5段，用":"分隔，各段允许大小写字母、数字、"+"、"/"、"="、"-"、"_"（第2段还额外允许 "*"），长度限制为：第1段至少1位，第2段0~255位，第3段1~64位，第4段1~64位，第5段至少1位（任意字符）。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --serial_number
    optional    string    body    **参数解释**：
    调用者绑定的MFA设备的序列号。在IAM控制台->「用户」->「安全设置」->「多因素认证设备」中获取。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为9到256个字符，只允许大小写字母、数字、"_"、"+"、"="、"/"、":"、","、"."、"@"、"-"。
    
    **默认取值**：
    不涉及。
  --source_identity
    optional    string    body    **参数解释**：
    调用链里最初调用者所声明的身份。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为2到64个字符，只允许大小写字母、数字、"_"、"+"、"="、","、"."、"@"、"-"。
    
    **默认取值**：
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：
    标签键。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为1到128个字符。只允许大小写字母、数字、空格、"_"、"."、":"、"="、"+"、"-"、"@"、"/"，且不能以 "&#95;sys&#95;" 开头。
    
    **默认取值**：
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：
    标签值。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为0到255个字符。只允许大小写字母、数字、空格、"_"、"."、":"、"/"、"="、"+"、"-"、"@"。取值可以为空字符串，不可以为null。
    
    **默认取值**：
    不涉及。
  --token_code
    optional    string    body    **参数解释**：
    调用者绑定的MFA设备上的6位纯数字。
    
    **约束限制**：
    只允许6位数字。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --transitive_tag_keys.[N]
    optional    array<string>    body    **参数解释**：
    随着临时安全凭证调用链持续透传的标签键列表。
    
    **约束限制**：
    该数组允许的元素个数最多为20。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud STS AssumeAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud STS AssumeAgency --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_session_name": "string",
    "agency_urn": "string",
    "duration_seconds": 0,
    "external_id": "string",
    "policy": "string",
    "policy_ids": [
      {}
    ],
    "provided_contexts": [
      {
        "context_assertion": "string",
        "context_provider_urn": "iam::system:contextProvider:IdentityCenter"
      }
    ],
    "serial_number": "string",
    "source_identity": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "token_code": "string",
    "transitive_tag_keys": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud STS AssumeAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_identity
    string    **参数解释**：
    调用链里最初调用者所声明的身份。
    
    **取值范围**：
    不涉及。
  assumed_agency
    string    **参数解释**：
    委托会话或信任委托会话信息。
    
    **取值范围**：
    不涉及。
  assumed_agency.urn
    string    **参数解释**：
    委托会话或信任委托会话的URN。
    
    **取值范围**：
    不涉及。
  assumed_agency.id
    string    **参数解释**：
    委托会话或信任委托会话的唯一标识，包含了委托ID和委托会话名称信息。
    
    **取值范围**：
    不涉及。
  credentials
    string    **参数解释**：
    生成的临时安全凭证。
    
    **取值范围**：
    不涉及。
  credentials.access_key_id
    string    **参数解释**：
    临时安全凭证的AK。
    
    **取值范围**：
    不涉及。
  credentials.expiration
    string    **参数解释**：
    临时安全凭证的失效时间。
    
    **取值范围**：
    不涉及。
  credentials.secret_access_key
    string    **参数解释**：
    临时安全凭证的SK。
    
    **取值范围**：
    不涉及。
  credentials.security_token
    string    **参数解释**：
    临时安全凭证的security_token。
    
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{domain_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
