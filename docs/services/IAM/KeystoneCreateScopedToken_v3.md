# KeystoneCreateScopedToken

该接口可以用于通过联邦认证方式获取scoped token。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST 03 /v3/auth/tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --auth.identity.methods.[N]
    required    array<string>    body    认证方法，该字段内容为“token”。
  --auth.identity.token.id
    required    string    body    联邦unscoped token的ID。
  --auth.scope.domain.id
    optional    string    body    账号ID，id与name二选一即可。
  --auth.scope.domain.name
    optional    string    body    账号名，id与name二选一即可。
  --auth.scope.project.domain.id
    optional    string    body    账号ID，id与name二选一即可。
  --auth.scope.project.domain.name
    optional    string    body    账号名，id与name二选一即可。
  --auth.scope.project.id
    optional    string    body    项目ID，id与name二选一即可。
  --auth.scope.project.name
    optional    string    body    项目名，id与name二选一即可。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneCreateScopedToken/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneCreateScopedToken/v3 --skeleton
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
        "token": {
          "id": "MIIatAYJKoZIhvcNAQcCoIIapTCCGqECAQExDTALB..."
        }
      },
      "scope": {
        "domain": {
          "id": "0b95b78b67fa045b38104c12fb...",
          "name": "IAMDomain"
        },
        "project": {
          "domain": {
            "id": "0b95b78b67fa045b38104c12fb...",
            "name": "IAMDomain"
          },
          "id": "0b95b78b67fa045b38104c12fb...",
          "name": "string"
        }
      }
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneCreateScopedToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  token.methods.[N]
    array<string>    获取token的方式。
  token.expires_at
    string    token过期时间。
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
  token.user.domain.name
    string    用户所属账号名。
  token.user.domain.id
    string    用户所属账号ID。
  token.user.OS-FEDERATION.groups.[N].id
    string    用户组ID。
  token.user.OS-FEDERATION.groups.[N].name
    string    用户组名称。
  token.user.OS-FEDERATION.identity_provider.id
    string    身份提供商ID。
  token.user.OS-FEDERATION.protocol.id
    string    协议ID。
  token.user.id
    string    用户ID。
  token.user.name
    string    用户名。
  token.user.password_expires_at
    string    密码过期时间（UTC时间），“”表示密码不过期。
  token.issued_at
    string    token下发时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "token": {
    "catalog": [
      {
        "endpoints": [
          {
            "id": "d2983f677ce14f1e81cbb6a9345a107a",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://iam.cn-north-1.myhwclouds.com/v3"
          }
        ],
        "id": "fd631b3426cb40f0919091d5861d8fea",
        "name": "keystone",
        "type": "identity"
      }
    ],
    "domain": {
      "id": "06aa2260a480cecc0f36c0086bb6cfe0",
      "name": "IAMDomain"
    },
    "expires_at": "2020-02-13T14:21:34.042000Z",
    "issued_at": "2020-02-12T14:21:34.042000Z",
    "methods": [
      "token"
    ],
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "secu_admin"
      }
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "06aa2260bb00cecc3f3ac0084a74038f",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "ACME"
        },
        "protocol": {
          "id": "saml"
        }
      },
      "domain": {
        "id": "06aa2260a480cecc0f36c0086bb6cfe0",
        "name": "IAMDomain"
      },
      "id": "LdQTDSC7zmJVIic3yaCbLBXDxPAdDxLg",
      "name": "FederationUser",
      "password_expires_at": ""
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
