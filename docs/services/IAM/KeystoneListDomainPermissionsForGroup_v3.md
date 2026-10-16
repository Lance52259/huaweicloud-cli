# KeystoneListDomainPermissionsForGroup

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询全局服务中的用户组权限。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/domains/{{domain_id}}/groups/{{group_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    用户组所属账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --group_id
    required    string    path    用户组ID，获取方式请参见：[获取用户组ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneListDomainPermissionsForGroup/v3 --cli-profile=profileName --domain_id=value --group_id=value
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
  roles.[N].domain_id
    string    权限所属账号ID。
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
    "self": "https://iam.myhuaweicloud.com/v3/domains/d78cbac186b744899480f25bd022f468/groups/077d71374b8025173f61c003ea0a11ac/roles"
  },
  "roles": [
    {
      "catalog": "CDN",
      "description": "Allow Query Domains",
      "description_cn": "查询域名信息",
      "display_name": "CDN Domain Viewer",
      "domain_id": null,
      "flag": "fine_grained",
      "id": "db4259cce0ce47c9903dfdc195eb453b",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/db4259cce0ce47c9903dfdc195eb453b"
      },
      "name": "system_all_11",
      "policy": {
        "Statement": [
          {
            "Action": [
              "cdn:configuration:queryDomains",
              "cdn:configuration:queryOriginServerInfo",
              "cdn:configuration:queryOriginConfInfo",
              "cdn:configuration:queryHttpsConf",
              "cdn:configuration:queryCacheRule",
              "cdn:configuration:queryReferConf",
              "cdn:configuration:queryChargeMode",
              "cdn:configuration:queryCacheHistoryTask",
              "cdn:configuration:queryIpAcl",
              "cdn:configuration:queryResponseHeaderList"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.1"
      },
      "type": "AX"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
