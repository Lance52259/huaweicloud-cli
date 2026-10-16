# CreateTemporaryAccessKeyByAgency

该接口可以用于通过委托来获取临时访问密钥（临时AK/SK）和securitytoken。

临时AK/SK和securitytoken是系统颁发给IAM用户的临时访问令牌，有效期为15分钟至24小时，过期后需要重新获取。临时AK/SK和securitytoken遵循权限最小化原则。鉴权时，临时AK/SK和securitytoken必须同时使用，请求头中需要添加“x-security-token”字段，使用方法详情请参考：[API签名参考](https://support.huaweicloud.com/devg-apisign/api-sign-provide.html) 。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST 01 /v3.0/OS-CREDENTIAL/securitytokens`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auth.identity.assume_role.agency_name
    required    string    body    委托名。
  --auth.identity.methods.[N]
    required    array<string>    body    认证方法，该字段内容为["assume_role"]。
  --auth.identity.assume_role.domain_id
    optional    string    body    委托方的账号ID。“domain_id”与“domain_name”至少填写一个。
  --auth.identity.assume_role.domain_name
    optional    string    body    委托方的账号名。“domain_id”与“domain_name”至少填写一个。
  --auth.identity.assume_role.duration_seconds
    optional    integer    body    AK/SK和securitytoken的有效期，时间单位为秒。取值范围：15min ~ 24h ，默认为15min。
  --auth.identity.assume_role.session_user.name
    optional    string    body    委托方对应的企业用户名。用户名需满足如下规则：长度5~64，只能包含大写字母、小写字母、数字（0-9）、特殊字符（"-"与"_"）且只能以字母开头。
  --auth.identity.policy.Statement.[N].Action.[N]
    optional    array<string>    body    授权项，指对资源的具体操作权限。
    > - 格式为：服务名:资源类型:操作，例：vpc:ports:create。
    > - 服务名为产品名称，例如ecs、evs和vpc等，服务名仅支持小写。 资源类型和操作没有大小写，要求支持通配符号*，无需罗列全部授权项。
  --auth.identity.policy.Statement.[N].Condition.{*}.{*}.[N]
    optional    array<string>    body    -
  --auth.identity.policy.Statement.[N].Effect
    optional    string    body    作用。包含两种：允许（Allow）和拒绝（Deny），既有Allow又有Deny的授权语句时，遵循Deny优先的原则。
  --auth.identity.policy.Statement.[N].Resource.[N]
    optional    array<string>    body    资源。规则如下：
    > - 可填 * 的五段式：<service-name>:<region>:<account-id>:<resource-type>:<resource-path>，例："obs:*:*:bucket:*"。
    > - region字段为*或用户可访问的region。service必须存在且resource属于对应service。
  --auth.identity.policy.Version
    optional    string    body    权限版本号，创建自定义策略时，该字段值填为“1.1”。
    > - 1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    > - 1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
```

## 请求示例

1. 执行 `hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "agency_name": "value",
          "domain_id": "value",
          "domain_name": "value",
          "duration_seconds": 1,
          "session_user": {
            "name": "value"
          }
        },
        "methods": [
          {}
        ],
        "policy": {
          "Statement": [
            {
              "Action": [
                {}
              ],
              "Condition": {
                "{*}": {
                  "{*}": [
                    {}
                  ]
                }
              },
              "Effect": "value",
              "Resource": [
                {}
              ]
            }
          ],
          "Version": "value"
        }
      }
    }
  }
}
```

```bash
hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  credential.expires_at
    string    AK/SK和securitytoken的过期时间。
  credential.access
    string    获取的AK。
  credential.secret
    string    获取的SK。
  credential.securitytoken
    string    securitytoken是将所获的AK、SK等信息进行加密后的字符串。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "credential": {
    "access": "E6DX0TF2ZREQ4ZAVM5CS",
    "expires_at": "2020-01-08T02:56:19.587000Z",
    "secret": "w9ePum0qdfac39ErLD0UdjofYkqort6Iw2bmR6Si",
    "securitytoken": "gQpjbi1ub3J0aC0..."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
