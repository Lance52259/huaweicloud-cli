# ListRolesForUserOnEnterpriseProject

该接口可用于查询企业项目直接关联用户的权限。
该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users/{{user_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目ID。
  --user_id
    required    string    path    用户ID。
```

## 请求示例

```bash
hcloud IAM ListRolesForUserOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roles.[N].catalog
    string    权限所在目录。
  roles.[N].display_name
    string    权限展示名称。
  roles.[N].description
    string    权限的英文描述。
  roles.[N].description_cn
    string    权限的中文描述信息。
  roles.[N].domain_id
    string    权限所属账号ID。
  roles.[N].flag
    string    该参数值为fine_grained时，标识此权限为系统内置的策略。
  roles.[N].id
    string    权限Id。
  roles.[N].name
    string    权限名称。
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
  roles.[N].type
    string    权限的显示模式。
    > - AX表示在domain层显示。
    > - XA表示在project层显示。
    > - AA表示在domain和project层均显示。
    > - XX表示在domain和project层均不显示。
    > - 自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "catalog": "CUSTOMED",
      "description": "The read-only permissions to all ECS resources, which can be used for statistics and survey.",
      "display_name": "Customed ECS Viewer",
      "domain_id": "9698542758bc422088c0c3eabfc30d12",
      "id": "24e7a89bffe443979760c4e9715c13a5",
      "name": "custom_9698542758bc422088c0c3eabfc30d12_0",
      "policy": {
        "Statement": [
          {
            "Action": [
              "ecs:*:get*",
              "ecs:*:list*",
              "ecs:blockDevice:use",
              "ecs:serverGroups:manage",
              "ecs:serverVolumes:use",
              "evs:*:get*",
              "evs:*:list*",
              "vpc:*:get*",
              "vpc:*:list*",
              "ims:*:get*",
              "ims:*:list*"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
