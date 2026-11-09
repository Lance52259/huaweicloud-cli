# KeystoneCreateAgencyToken

该接口可以用于获取委托方的token。

例如：A账号希望B账号管理自己的某些资源，所以A账号创建了委托给B账号，则A账号为委托方，B账号为被委托方。那么B账号可以通过该接口获取委托token。B账号仅能使用该token管理A账号的委托资源，不能管理自己账号中的资源。如果B账号需要管理自己账号中的资源，则需要获取自己的用户token。

token是系统颁发给用户的访问令牌，承载用户的身份、权限等信息。调用IAM以及其他云服务的接口时，可以使用本接口获取的token进行鉴权。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。如果使用全局区域的Endpoint调用，该token可以在所有区域使用；如果使用非全局区域的Endpoint调用，则该token仅在该区域生效，不能跨区域使用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

> - token的有效期为24小时，建议进行缓存，避免频繁调用。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST 02 /v3/auth/tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --nocatalog
    optional    string    query    如果设置该参数，返回的响应体中将不显示catalog信息。任何非空字符串都将解释为true，并使该字段生效。
  --auth.identity.assume_role.agency_name
    required    string    body    委托方A创建的委托的名称。
  --auth.identity.methods.[N]
    required    array<string>    body    token的获取方式，该字段内容为["assume_role"]。
  --auth.identity.assume_role.domain_id
    optional    string    body    委托方A的账号ID。“domain_id”与“domain_name”至少填写一个。
  --auth.identity.assume_role.domain_name
    optional    string    body    委托方A的账号名称。“domain_id”与“domain_name”至少填写一个。
  --auth.scope.domain.id
    optional    string    body    委托方A的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.domain.name
    optional    string    body    委托方A的账号名，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.project.id
    optional    string    body    委托方A项目的ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --auth.scope.project.name
    optional    string    body    委托方A项目的名称，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneCreateAgencyToken/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneCreateAgencyToken/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "agency_name": "IAMAgency",
          "domain_id": "1331e5cff2a74d76b03da1225910e31d",
          "domain_name": "IAMDomainA"
        },
        "methods": [
          {}
        ]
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
hcloud IAM KeystoneCreateAgencyToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.methods.[N]
    array<string>    获取token的方式。
  token.expires_at
    string    token到期时间。
  token.issued_at
    string    token下发时间。
  token.assumed_by.user.name
    string    被委托方B中IAM用户的用户名。
  token.assumed_by.user.id
    string    被委托方B中IAM用户的用户ID。
  token.assumed_by.user.domain.name
    string    被委托方B的账号名称。
  token.assumed_by.user.domain.id
    string    被委托方B的账号ID。
  token.assumed_by.user.password_expires_at
    string    被委托方B中IAM用户的密码过期时间（UTC时间），“”表示密码不过期。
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
    string    委托方A的账号名称。
  token.domain.id
    string    委托方A的账号ID。
  token.project.name
    string    委托方A的项目名称。
  token.project.id
    string    委托方A的项目ID。
  token.project.domain.name
    string    委托方A的账号名称。
  token.project.domain.id
    string    委托方A的账号ID。
  token.roles.[N].name
    string    权限名称。
  token.roles.[N].id
    string    权限ID。默认显示为0，非真实权限ID。
  token.user.name
    string    委托方A账号名/委托名。
  token.user.id
    string    委托ID。
  token.user.domain.id
    string    委托方A的账号ID。
  token.user.domain.name
    string    委托方A的账号名称。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "assumed_by": {
      "user": {
        "domain": {
          "id": "a2cd82a33fb043dc9304bf72a0f38f00",
          "name": "IAMDomainB"
        },
        "id": "0760a0bdee8026601f44c006524b17a9",
        "name": "IAMUserB",
        "password_expires_at": ""
      }
    },
    "catalog": [
      {
        "endpoints": [
          {
            "id": "33e1cbdd86d34e89a63cf8ad16a5f49f",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://iam.myhuaweicloud.com/v3.0"
          }
        ],
        "id": "100a6a3477f1495286579b819d399e36",
        "name": "iam",
        "type": "iam"
      }
    ],
    "domain": {
      "id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMDomainA"
    },
    "expires_at": "2020-01-05T05:05:17.429000Z",
    "issued_at": "2020-01-04T05:05:17.429000Z",
    "methods": [
      "assume_role"
    ],
    "roles": [
      {
        "id": "0",
        "name": "op_gated_eip_ipv6"
      },
      {
        "id": "0",
        "name": "op_gated_rds_mcs"
      }
    ],
    "user": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomainA"
      },
      "id": "0760a9e2a60026664f1fc0031f9f205e",
      "name": "IAMDomainA/IAMAgency"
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
    "message": "The X-Auth-Token is invalid!",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "You have no right to do this action",
    "title": "Forbidden"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
