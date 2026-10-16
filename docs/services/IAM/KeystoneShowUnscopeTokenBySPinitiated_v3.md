# KeystoneShowUnscopeTokenBySPinitiated

该接口可以用于通过SP initiated的联邦认证方式获取unscoped token。

Unscoped token不能用来鉴权，若联邦用户需要使用token进行鉴权，请参考[获取联邦认证scoped token](https://support.huaweicloud.com/api-iam/iam_13_0604.html)获取scoped token。
该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。
> - 该接口支持通过页面单点认证 （WebSSO）和增强客户端代理（ECP）两种方式获取token。通过不同的请求header区分，具体使用请参考Request Header参数说明。
> - 不建议直接调用该接口，请使用openstackclient获取token。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/auth`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --PAOS
    optional    string    header    - 通过页面单点认证 （WebSSO）方式获取token时，不需要该参数。
    - 增强客户端代理（ECP）获取token时，该字段需取值如下：
    urn:oasis:names:tc:SAML:2.0:profiles:SSO:ecp
  --idp_id
    required    string    path    身份提供商的ID。
  --protocol_id
    required    string    path    协议ID。
```

## 请求示例

```bash
hcloud IAM KeystoneShowUnscopeTokenBySPinitiated/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    "catalog": [],
    "expires_at": "2020-02-13T15:13:52.166000Z",
    "issued_at": "2020-02-12T15:13:52.166000Z",
    "methods": [
      "mapped"
    ],
    "roles": [],
    "user": {
      "OS-FEDERATION": {
        "groups": [],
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
      "name": "FederationUser"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
