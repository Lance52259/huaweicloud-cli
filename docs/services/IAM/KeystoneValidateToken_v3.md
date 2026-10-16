# KeystoneValidateToken

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)校验本账号中IAM用户token的有效性，或IAM用户校验自己token的有效性。管理员仅能校验本账号中IAM用户token的有效性，不能校验其他账号中IAM用户token的有效性。如果被校验的token有效，则返回该token的详细信息。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/auth/tokens`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Subject-Token
    required    string    header    待校验的token。
  --nocatalog
    optional    string    query    如果设置该参数，返回的响应体中将不显示catalog信息。任何非空字符串都将解释为true，并使该字段生效。
```

## 请求示例

```bash
hcloud IAM KeystoneValidateToken/v3 --cli-profile=profileName --X-Subject-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "token": {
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
      },
      {
        "endpoints": [
          {
            "id": "29319cf2052d4e94bcf438b55d143832",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://bss.myhuaweicloud.com/v1.0"
          }
        ],
        "id": "c6db69fabbd549908adcb861c7e47ca4",
        "name": "bssv1",
        "type": "bssv1"
      }
    ],
    "domain": {
      "id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMDomain"
    },
    "expires_at": "2020-01-04T09:08:49.965000Z",
    "issued_at": "2020-01-03T09:08:49.965000Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "secu_admin"
      },
      {
        "id": "0",
        "name": "te_agency"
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
### 错误响应示例（HTTP 404）

```json
{
  "error": {
    "code": 404,
    "message": "X-Subject-Token is invalid in the request",
    "title": "Not Found"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
