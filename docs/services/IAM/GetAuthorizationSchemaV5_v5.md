# GetAuthorizationSchemaV5

该接口可以用于查询指定云服务的授权概要。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/authorization-schemas/services/{{service_code}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_code
    required    string    path    服务名称缩写，长度为1到56个字符，只包含字母、数字和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM GetAuthorizationSchemaV5/v5 --cli-profile=profileName --service_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version
    string    服务授权概要的版本号。
  actions.[N].name
    string    三段式的授权项名称，例如"iam:policies:createV5"。
  actions.[N].access_level
    string    在策略中使用此授权项时授予的访问级别。
  actions.[N].permission_only
    boolean    该授权项是否仅作为权限点，不对应任何操作。
  actions.[N].description.en_US
    string    英文描述。
  actions.[N].description.zh_CN
    string    中文描述。
  actions.[N].aliases.[N]
    array<string>    三段式的授权项名称，例如"iam:policies:createV5"。
  actions.[N].resources.[N].urn_template
    string    统一资源名称模板，表示可以通过这类资源的统一资源名称对该授权项进行资源粒度的授权。
  actions.[N].resources.[N].required
    boolean    标识该资源类型是否是这个授权项必选的，即授权项一定涉及对这类资源的操作；例如subnet是vpc:subnets:get的必选资源类型；而ou是organizations::tagResource的可选资源类型，因为organizations::tagResource操作的资源还可能是account或者policy。
  actions.[N].resources.[N].condition_keys.[N]
    array<string>    条件键的名称。
  actions.[N].condition_keys.[N]
    array<string>    条件键的名称。
  resources.[N].type_name
    string    云服务资源类型名称。
  resources.[N].urn_template
    string    统一资源名称模板，表示可以通过这类资源的统一资源名称对该授权项进行资源粒度的授权。
  conditions.[N].key
    string    条件键的名称。
  conditions.[N].value_type
    string    条件值的数据类型。
  conditions.[N].multi_valued
    boolean    条件值是否为多值。
  conditions.[N].description.en_US
    string    英文描述。
  conditions.[N].description.zh_CN
    string    中文描述。
  operations.[N].operation_id
    string    OpenAPI的操作标识符。
  operations.[N].operation_action
    string    三段式的授权项名称，例如"iam:policies:createV5"。
  operations.[N].dependent_actions.[N]
    array<string>    三段式的授权项名称，例如"iam:policies:createV5"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "access_level": "write",
      "condition_keys": [
        "sts:ExternalId",
        "sts:SourceIdentity",
        "sts:TransitiveTagKeys",
        "sts:AgencySessionName",
        "g:RequestTag/\u003ctag-key\u003e",
        "g:TagKeys",
        "g:SourceAccount",
        "g:SourceUrn",
        "saml:namequalifier",
        "saml:sub",
        "saml:sub_type"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials that you can use to access resources that you might not normally have access to.",
        "zh_CN": "授予权限以获取一组可用来访问您通常无法访问的资源的临时安全凭证。"
      },
      "name": "sts:agencies:assume",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "saml:namequalifier",
        "saml:sub",
        "saml:sub_type",
        "saml:aud",
        "saml:iss",
        "g:TagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "sts:TransitiveTagKeys",
        "sts:SourceIdentity",
        "sts:AgencySessionName"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials for users who have been authenticated via a SAML authentication response.",
        "zh_CN": "授予权限为通过 SAML 身份验证响应验证的用户获取一组临时安全凭证。"
      },
      "name": "sts:agencies:assumeWithSAML",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "oidc:amr",
        "oidc:aud",
        "oidc:sub",
        "oidc:iss",
        "g:TagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "sts:TransitiveTagKeys",
        "sts:SourceIdentity",
        "sts:AgencySessionName"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials for users who have been authenticated with a OIDC provider token.",
        "zh_CN": "授予权限为通过 OIDC 身份提供商令牌验证的用户获取一组临时安全凭证。"
      },
      "name": "sts:agencies:assumeWithOIDC",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:RequestContextProviders",
        "sts:RequestContext/\u003ccontext-key\u003e"
      ],
      "description": {
        "en_US": "Grants permission to set trusted context on a STS session.",
        "zh_CN": "授予权限以设置STS会话的可信上下文。"
      },
      "name": "sts::setContext",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "description": {
        "en_US": "Grants permission to create a context assertion.",
        "zh_CN": "授予权限以创建可信上下文断言。"
      },
      "name": "sts::createContextAssertion",
      "permission_only": false,
      "resources": [
        {
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:contextProvider:\u003cprovider-name\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "description": {
        "en_US": "Grants permission to decode additional information about the authorization status of a request from an encoded message returned in response to a request.",
        "zh_CN": "授予权限以从为响应请求而返回的编码消息中解码有关请求授权状态的其他信息。"
      },
      "name": "sts::decodeAuthorizationMessage",
      "permission_only": false
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:SourceIdentity"
      ],
      "description": {
        "en_US": "Grants permission to set a source identity on a STS session.",
        "zh_CN": "授予在 STS 会话上设置源身份的权限。"
      },
      "name": "sts::setSourceIdentity",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "tagging",
      "condition_keys": [
        "sts:TransitiveTagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "g:TagKeys"
      ],
      "description": {
        "en_US": "Grants permission to add tags to a STS session.",
        "zh_CN": "授予权限以将标签添加至 STS 会话。"
      },
      "name": "sts::tagSession",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:DurationTime",
        "sts:ServiceName"
      ],
      "description": {
        "en_US": "Grants permission to get the service bearer token.",
        "zh_CN": "授予权限获取一个绑定至某服务的 Bearer Token。"
      },
      "name": "sts::createServiceBearerToken",
      "permission_only": true
    }
  ],
  "conditions": [
    {
      "description": {
        "en_US": "Filters access by the context provider URNs.",
        "zh_CN": "按上下文提供者 URN 筛选访问权限。"
      },
      "key": "sts:RequestContextProviders",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the session context key-value pairs embedded in the signed context assertion.",
        "zh_CN": "按嵌入在已签名上下文断言中的上下文键值对来筛选访问权限。"
      },
      "key": "sts:RequestContext/\u003ccontext-key\u003e",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the external ID that is passed in the request.",
        "zh_CN": "按您代入另一个账户中的角色时所需的唯一标识符筛选访问权限。"
      },
      "key": "sts:ExternalId",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the source identity that is passed in the request.",
        "zh_CN": "按照在请求中传递的源身份筛选访问权限。"
      },
      "key": "sts:SourceIdentity",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the transitive tag keys that are passed in the request.",
        "zh_CN": "按照在请求中传递的可传递标签键筛选访问权限。"
      },
      "key": "sts:TransitiveTagKeys",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the agency session name required when you assume an agency.",
        "zh_CN": "按您代入角色时所需的角色会话名称筛选访问权限。"
      },
      "key": "sts:AgencySessionName",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the duration times when you create a bearer token.",
        "zh_CN": "按照创建 Bearer Token 的持续时间筛选访问权限。"
      },
      "key": "sts:DurationTime",
      "multi_valued": false,
      "value_type": "numeric"
    },
    {
      "description": {
        "en_US": "Filters access by the service name when you create a bearer token.",
        "zh_CN": "按照创建 Bearer Token 的服务名筛选访问权限。"
      },
      "key": "sts:ServiceName",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the hash value of the issuer, account ID, and friendly name.",
        "zh_CN": "按照颁发者、账号 ID 和友好名称的哈希值筛选访问权限。"
      },
      "key": "saml:namequalifier",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the subject of the claim (the SAML user ID).",
        "zh_CN": "按照声明的主体筛选访问权限。"
      },
      "key": "saml:sub",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the value persistent, transient, or the full Format URI.",
        "zh_CN": "按照 persistent、transient 值或完整格式 URI 筛选访问权限。"
      },
      "key": "saml:sub_type",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the endpoint URL to which SAML assertions are presented.",
        "zh_CN": "按照提供 SAML 断言的终端节点 URL 筛选访问权限。"
      },
      "key": "saml:aud",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by on the issuer, which is represented by a URN.",
        "zh_CN": "按照以 URN 表示的颁发者筛选访问权限。"
      },
      "key": "saml:iss",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the amr claim.",
        "zh_CN": "按照 amr 声明筛选访问权限。"
      },
      "key": "oidc:amr",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the azp claim if it is present; otherwise, filters by the aud claim.",
        "zh_CN": "若 azp 声明存在，按照 azp 筛选访问权限；若 azp 声明不存在，则按照 aud 声明筛选访问权限。"
      },
      "key": "oidc:aud",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the sub claim.",
        "zh_CN": "按照 sub 声明筛选访问权限。"
      },
      "key": "oidc:sub",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the iss claim.",
        "zh_CN": "按照 iss 声明筛选访问权限。"
      },
      "key": "oidc:iss",
      "multi_valued": false,
      "value_type": "string"
    }
  ],
  "operations": [
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assume",
      "operation_id": "AssumeAgency"
    },
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assumeWithSAML",
      "operation_id": "AssumeAgencyWithSAML"
    },
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assumeWithOIDC",
      "operation_id": "AssumeAgencyWithOIDC"
    },
    {
      "operation_action": "sts::decodeAuthorizationMessage",
      "operation_id": "DecodeAuthorizationMessage"
    },
    {
      "operation_action": "sts::createContextAssertion",
      "operation_id": "CreateContextAssertion"
    }
  ],
  "resources": [
    {
      "type_name": "assumed-agency",
      "urn_template": "sts::\u003caccount-id\u003e:assumed-agency:\u003cagency-name\u003e/\u003csession-name\u003e"
    }
  ],
  "version": "v1"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
