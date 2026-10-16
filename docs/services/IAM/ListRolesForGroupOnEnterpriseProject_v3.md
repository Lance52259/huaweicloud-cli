# ListRolesForGroupOnEnterpriseProject

该接口可用于查询企业项目已关联用户组的权限。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/groups/{{group_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    待查询企业项目ID。
  --group_id
    required    string    path    待查询用户组。
```

## 请求示例

```bash
hcloud IAM ListRolesForGroupOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --group_id=value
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
      "description": "u81eau5b9au4e49u6743u9650",
      "description_cn": null,
      "display_name": "XpBdkPYCCx",
      "domain_id": "0456fd5a278033120f37c006683abf00",
      "flag": null,
      "id": "5d1b6256331f4fb494534bf2406986c6",
      "name": "custom_policy1",
      "policy": {
        "Statement": [
          {
            "Action": [
              "aaa:a*b:baa*"
            ],
            "Condition": null,
            "Effect": "deny",
            "Resource": null
          },
          {
            "Action": [
              "aaa:a*b:bab*"
            ],
            "Condition": null,
            "Effect": "Allow",
            "Resource": null
          }
        ],
        "Version": "1.1"
      },
      "type": "XA"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find domain: dd87a1a8-8602-45a8-8145-not-exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
