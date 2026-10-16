# KeystoneListAllProjectPermissionsForGroup

该接口可以用于管理员查询用户组所有项目服务权限列表。 该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-INHERIT/domains/{{domain_id}}/groups/{{group_id}}/roles/inherited_to_projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID，获取方式请参见：[获取项目名称、项目ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --group_id
    required    string    path    用户组ID，获取方式请参见：[获取用户组ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneListAllProjectPermissionsForGroup/v3 --cli-profile=profileName --domain_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  roles.[N].flag
    string    该参数值为fine_grained时，标识此权限为系统内置的策略。
  roles.[N].description_cn
    string    权限的中文描述信息。
  roles.[N].catalog
    string    权限所在目录。
  roles.[N].name
    string    权限名。携带在用户的token中，云服务根据该名称来判断用户是否有权限访问。
  roles.[N].description
    string    权限描述信息。
  roles.[N].links.self
    string    资源链接地址。
  roles.[N].links.previous
    string    前一邻接资源链接地址。
  roles.[N].links.next
    string    后一邻接资源链接地址。
  roles.[N].id
    string    权限ID。
  roles.[N].display_name
    string    权限展示名。
  roles.[N].type
    string    权限的显示模式。
    > - AX表示在domain层显示。
    > - XA表示在project层显示。
    > - AA表示在domain和project层均显示。
    > - XX表示在domain和project层均不显示。
    > - 自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）。
  roles.[N].policy.Depends.[N].catalog
    string    权限所在目录。
  roles.[N].policy.Depends.[N].display_name
    string    权限展示名。
  roles.[N].policy.Statement.[N].Action.[N]
    array<string>    授权项，指对资源的具体操作权限，不超过100个。
    > - 格式为：服务名:资源类型:操作，例：vpc:ports:create。
    > - 服务名为产品名称，例如ecs、evs和vpc等，服务名仅支持小写。 资源类型和操作没有大小写，要求支持通配符号*，无需罗列全部授权项。
    > - 当自定义策略为委托自定义策略时，该字段值为：``` "Action": ["iam:agencies:assume"]```。
  roles.[N].policy.Statement.[N].Effect
    string    作用。包含两种：允许（Allow）和拒绝（Deny），既有Allow又有Deny的授权语句时，遵循Deny优先的原则。
  roles.[N].policy.Statement.[N].Condition
    object    限制条件。不超过10个。
  roles.[N].policy.Statement.[N].Resource
    object    资源。数组长度不超过10，每个字符串长度不超过128，规则如下：
    > - 可填 * 的五段式：<service-name>:<region>:<account-id>:<resource-type>:<resource-path>，例："obs:*:*:bucket:*"。
    > - region字段为*或用户可访问的region。service必须存在且resource属于对应service。
    > - 当该自定义策略为委托自定义策略时，该字段类型为Object，值为：```"Resource": {"uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]}```。
  roles.[N].policy.Version
    string    权限版本号。
    > - 1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    > - 1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  roles.[N].updated_time
    string    权限更新时间。
  roles.[N].created_time
    string    权限创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/roles"
  },
  "roles": [
    {
      "catalog": "VulnScan",
      "description": "Vulnerability Scan Service administrator of tasks and reports.",
      "description_cn": "漏洞扫描服务（VSS）管理员，拥有该服务下的所有权限",
      "display_name": "VSS Administrator",
      "domain_id": null,
      "id": "0af84c1502f447fa9c2fa18083fbb87e",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/0af84c1502f447fa9c2fa18083fbb87e"
      },
      "name": "wscn_adm",
      "policy": {
        "Depends": [
          {
            "catalog": "BASE",
            "display_name": "Server Administrator"
          },
          {
            "catalog": "BASE",
            "display_name": "Tenant Guest"
          }
        ],
        "Statement": [
          {
            "Action": [
              "WebScan:*:*"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.0"
      },
      "type": "XA"
    },
    {
      "catalog": "CSE",
      "description": "All permissions of CSE service.",
      "description_cn": "微服务引擎服务管理员权限",
      "display_name": "CSE Admin",
      "domain_id": null,
      "flag": "fine_grained",
      "id": "0b5ea44ebdc64a24a9c372b2317f7e39",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/0b5ea44ebdc64a24a9c372b2317f7e39"
      },
      "name": "system_all_34",
      "policy": {
        "Statement": [
          {
            "Action": [
              "cse:*:*",
              "ecs:*:*",
              "evs:*:*",
              "vpc:*:*"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.1"
      },
      "type": "XA"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
