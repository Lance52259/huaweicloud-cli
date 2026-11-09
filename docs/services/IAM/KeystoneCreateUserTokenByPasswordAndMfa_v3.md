# KeystoneCreateUserTokenByPasswordAndMfa

该接口可以用于通过用户名/密码+虚拟MFA的方式进行认证，在IAM用户开启了的登录保护功能，并选择通过虚拟MFA验证时获取IAM用户token。

token是系统颁发给用户的访问令牌，承载用户的身份、权限等信息。调用IAM以及其他云服务的接口时，可以使用本接口获取的token进行鉴权。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。如果使用全局区域的Endpoint调用，该token可以在所有区域使用；如果使用非全局区域的Endpoint调用，则该token仅在该区域生效，不能跨区域使用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。
> - token的有效期为24小时，建议进行缓存，避免频繁调用。
> - 通过Postman获取用户token示例请参见：[如何通过Postman获取用户token](https://support.huaweicloud.com/iam_faq/iam_01_034.html)。
> - 如果需要获取具有Security Administrator权限的token，请参见：[IAM 常见问题](https://support.huaweicloud.com/iam_faq/iam_01_0608.html)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST 01 /v3/auth/tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --nocatalog
    optional    string    query    如果设置该参数，返回的响应体中将不显示catalog信息。任何非空字符串都将解释为true，并使该字段生效。
  --auth.identity.methods.[N]
    required    array<string>    body    认证方法，该字段内容为["password", "totp"]。
  --auth.identity.password.user.domain.name
    required    string    body    IAM用户所属账号名，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.identity.password.user.name
    required    string    body    IAM用户名，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.identity.password.user.password
    required    string    body    IAM用户的登录密码。
  --auth.identity.totp.user.id
    required    string    body    已开启虚拟MFA方式的登录保护的IAM用户ID。
  --auth.identity.totp.user.passcode
    required    string    body    虚拟MFA验证码，在MFA应用程序中获取动态验证码，获取方法请参见：[如何获取虚拟MFA验证码](https://support.huaweicloud.com/iam_faq/iam_01_0001.html)。
  --auth.scope.domain.id
    optional    string    body    IAM用户所属账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.domain.name
    optional    string    body    IAM用户所属账号名称，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.project.id
    optional    string    body    IAM用户所属账号的项目ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.project.name
    optional    string    body    IAM用户所属账号的项目名称，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": {
      "identity": {
        "methods": [
          {}
        ],
        "password": {
          "user": {
            "domain": {
              "name": "IAMDomain"
            },
            "name": "IAMUser",
            "password": "IAMPassword"
          }
        },
        "totp": {
          "user": {
            "id": "7116d09f88fa41908676fdd4b039e95b",
            "passcode": "*********"
          }
        }
      },
      "scope": {
        "domain": {
          "id": "d78cbac186b744899480f25bd022f468",
          "name": "IAMDomain"
        },
        "project": {
          "id": "aa2d97d7e62c4b7da3ffdfc11551f878",
          "name": "cn-north-1"
        }
      }
    }
  },
  "query": {
    "nocatalog": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.catalog.[N].type
    string    该接口所属服务。
  token.catalog.[N].id
    string    服务ID。
  token.catalog.[N].name
    string    服务名称。
  token.catalog.[N].endpoints.[N].url
    string    终端节点的URL。
  token.catalog.[N].endpoints.[N].region
    string    终端节点所属区域。
  token.catalog.[N].endpoints.[N].region_id
    string    终端节点所属区域ID。
  token.catalog.[N].endpoints.[N].interface
    string    接口类型，描述接口在该终端节点的可见性。值为“public”，表示该接口为公开接口。
  token.catalog.[N].endpoints.[N].id
    string    终端节点ID。
  token.domain.name
    string    用户所属账号名。
  token.domain.id
    string    用户所属账号ID。
  token.expires_at
    string    token过期时间。
  token.issued_at
    string    token下发时间。
  token.methods.[N]
    array<string>    获取token的方式。
  token.project.name
    string    项目名。
  token.project.id
    string    项目ID。
  token.project.domain.name
    string    账号名。
  token.project.domain.id
    string    账号ID。
  token.roles.[N].name
    string    权限名称。
  token.roles.[N].id
    string    权限ID。默认显示为0，非真实权限ID。
  token.user.name
    string    IAM用户名。
  token.user.id
    string    IAM用户ID。
  token.user.password_expires_at
    string    密码过期时间（UTC时间），“”表示密码不过期。
  token.user.domain.name
    string    IAM用户所属账号名称。
  token.user.domain.id
    string    IAM用户所属账号ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "catalog": [],
    "expires_at": "2020-01-04T09:05:22.701000Z",
    "issued_at": "2020-01-03T09:05:22.701000Z",
    "methods": [
      "password",
      "totp"
    ],
    "project": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomain"
      },
      "id": "aa2d97d7e62c4b7da3ffdfc11551f878",
      "name": "cn-north-1"
    },
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "op_gated_OBS_file_protocol"
      },
      {
        "id": "0",
        "name": "op_gated_Video_Campus"
      }
    ],
    "user": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomain"
      },
      "id": "7116d09f88fa41908676fdd4b039e95b",
      "name": "IAMUser",
      "password_expires_at": ""
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "The request body is invalid",
    "title": "Bad Request"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "The username or password is wrong.",
    "title": "Unauthorized"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
