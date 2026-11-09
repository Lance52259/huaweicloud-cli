# AssumeAgencyWithSAML

为通过 SAML 身份验证响应（SAML Authentication Response）验证的用户返回一组临时安全凭证。此操作提供了一种机制，可以让外部的 SAML 身份提供商使用信任委托的临时安全凭证华为云访问，而无需使用 IAM 用户的凭证。

**会话持续时间：**
默认情况下，通过 AssumeAgencyWithSAML 创建的临时安全凭证有效期为一小时。您可以使用可选的 duration_seconds 参数或者 SAML 身份验证响应中 SessionNotOnOrAfter 值和 SessionDuration 值来指定会话的持续时间，最终的会话持续时间以三者中较短的一个为准，且会话的持续时间不能超过委托设置的最大会话时长限制。duration_seconds 取值范围是从 900 秒（15 分钟）到该信任委托设置的最大会话持续时长，最大会话持续时长的取值范围可以从 1 小时到 12 小时。注意：委托链会将您的会话持续时间限制为最多一小时，当您使用 AssumeAgency API 操作来进行委托链的切换时，如果您提供了大于一小时的 duration_seconds 参数值，该操作将会失败。

**权限：**
调用 AssumeAgencyWithSAML 不需要使用华为云凭证。调用者的身份是通过使用您上传的 SAML 提供商元数据文档中的密钥进行验证的。
您可以使用 policy 和 policy_ids 参数传递自定义策略和已有的身份策略来限制本次会话获得的临时安全凭证的权限范围，最终获得临时安全凭证的权限是 policy 和 policy_ids 与信任委托身上附加的身份策略的交集。

**标签：**
在信任委托的信任策略中添加了 sts::tagSession 授权项时，您可以配置您的身份提供商，将属性作为会话标签 (Session Tags) 传递到 SAML 断言中。每个会话标签由一个键（Key）和一个值（Value）组成。您最多可以传递 20 个会话标签。纯文本形式的会话标签键不得超过 128 个字符，值不得超过 255 个字符。您也可以传递与信任委托身上标签同名的会话标签，此时会话标签会覆盖具有相同键的信任委托标签。您可以将会话标签设置为可传递的 (Transitive)，可传递的会话标签在角色链期间会持续保留。

**SAML 配置：**
在您的应用程序调用 AssumeAgencyWithSAML 之前，您必须使用您的账号在 IAM 中创建 SAML 提供商和信任委托，并在信任委托的信任策略中指定该 SAML 提供商，然后还需要配置您的 SAML 身份提供商以发布 IAM 所需的声明 (Claims)。

- 云服务：STS（STS）
- 接口版本：v1
- 请求方式：`POST /v5/agencies/assume-with-saml`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_urn
    required    string    body    **参数解释**：
    目标信任委托的URN，在IAM新版控制台的「委托」页面中获取。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度最大为1500个字符。
    
    **默认取值**：
    不涉及。
  --provider_urn
    required    string    body    **参数解释**：
    SAML提供商的URN，在IAM新版控制台的「身份提供商」页面中获取。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度最大为1500个字符。
    
    **默认取值**：
    不涉及。
  --saml_assertion
    required    string    body    **参数解释**：
    由SAML身份提供商提供的Base64编码的SAML身份验证响应。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度为4到100000个字符，只允许大小写字母、数字、"+"、"/"，末尾可跟0到2个"="。
    
    **默认取值**：
    不涉及。
  --duration_seconds
    optional    integer    body    **参数解释**：
    获得的临时安全凭证的有效时间（单位：秒）。
    
    **约束限制**：
    请注意，该时间需要小于信任委托本身设置的最大会话持续时间。同时最终的会话持续时间以duration_seconds、 SAML身份验证响应中SessionNotOnOrAfter值和SessionDuration值三者中较短的一个为准。
    
    **取值范围**：
    取值范围为[900,43200]。
    
    **默认取值**：
    默认值为3600。
  --policy
    optional    string    body    **参数解释**：
    自定义策略，用于进一步限制临时安全凭证的权限范围。
    
    **约束限制**：
    本次会话获得的临时安全凭证的权限范围不会超过该自定义策略指定的权限。
    长度为2到4096个字符。
    
    **取值范围**：
    不涉及。
    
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud STS AssumeAgencyWithSAML --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud STS AssumeAgencyWithSAML --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_urn": "string",
    "duration_seconds": 0,
    "policy": "string",
    "policy_ids": [
      {}
    ],
    "provider_urn": "string",
    "saml_assertion": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud STS AssumeAgencyWithSAML --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_identity
    string    **参数解释**：
    SAML断言中SourceIdentity属性值所申明的身份。
    
    **约束限制**：
    不涉及。
  assumed_agency
    string    **参数解释**：
    信任委托会话信息。
    
    **取值范围**：
    不涉及。
  assumed_agency.urn
    string    **参数解释**：
    信任委托会话的URN。
    
    **取值范围**：
    不涉及。
  assumed_agency.id
    string    **参数解释**：
    信任委托会话的唯一标识，包含了信任委托ID和信任委托会话名称信息。
    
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
  audience
    string    **参数解释**：
     SAML断言中SubjectConfirmationData元素的Recipient属性值。
    
    **约束限制**：
    不涉及。
  issuer
    string    **参数解释**：
    SAML断言中Issuer元素的值。
    
    **约束限制**：
    不涉及。
  name_qualifier
    string    **参数解释**：
    以下三部分的哈希值：issuer、华为云账号的Account ID以及IAM中SAML提供商的名称（URN的最后一部分）。name_qualifier和subject的组合可用于唯一标识用户。下面的伪代码展示了哈希值的计算方式：BASE64 ( SHA1 ( "https://example.com/saml" + "8c1eef3a241945f69c3d3axxxxxxxxxx" + "/MySAMLIdPName" ) )
    
    **约束限制**：
    不涉及。
  subject
    string    **参数解释**：
     SAML断言中Subject元素的NameID元素的值。
    
    **约束限制**：
    不涉及。
  subject_type
    string    **参数解释**：
     NameID的格式，由SAML断言中NameID元素的Format属性定义。格式的典型示例是transient（临时）或persistent（持久）。 如果该格式包含前缀urn:oasis:names:tc:SAML:2.0:nameid-format，该前缀将被移除。例如，urn:oasis:names:tc:SAML:2.0:nameid-format:transient将作为transient返回。如果格式包含任何其他前缀，则直接返回该格式而不作任何修改。
    
    **约束限制**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{account_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "audience": "https://auth.huaweicloud.com/authui/v5/saml",
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  },
  "issuer": "https://demo-idp.com",
  "name_qualifier": "OB60V...5Ke5EnHU=",
  "source_identity": "DevUser123",
  "subject": "demo@example.com",
  "subject_type": "persistent"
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
