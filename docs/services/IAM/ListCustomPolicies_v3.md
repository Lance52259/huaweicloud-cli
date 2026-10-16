# ListCustomPolicies

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询自定义策略列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-ROLE/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page
    optional    integer    query    分页查询时数据的页数，查询值最小为1。需要与per_page同时存在。
  --per_page
    optional    integer    query    分页查询时每页的数据个数，取值范围为[1,300]。需要与page同时存在。
```

## 请求示例

```bash
hcloud IAM ListCustomPolicies/v3 --cli-profile=profileName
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
    string    自定义策略所属账号ID。
  roles.[N].updated_time
    string    自定义策略更新时间。
  roles.[N].created_time
    string    自定义策略创建时间。
  roles.[N].description_cn
    string    自定义策略的中文描述信息。
  roles.[N].catalog
    string    自定义策略所在目录。
  roles.[N].name
    string    自定义策略名。
  roles.[N].description
    string    自定义策略的描述信息。
  roles.[N].links.self
    string    资源链接地址。
  roles.[N].id
    string    自定义策略ID。
  roles.[N].display_name
    string    自定义策略展示名。
  roles.[N].type
    string    自定义策略的显示模式。
    > - AX表示在domain层显示。
    > - XA表示在project层显示。
    > - 自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）。
  roles.[N].policy.Version
    string    权限版本号，创建自定义策略时，该字段值填为“1.1”。
    > - 1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    > - 1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  roles.[N].policy.Statement.[N].Action.[N]
    array<string>    授权项，指对资源的具体操作权限。
    > - 格式为：服务名:资源类型:操作，例：vpc:ports:create。
    > - 服务名为产品名称，例如ecs、evs和vpc等，服务名仅支持小写。 资源类型和操作没有大小写，要求支持通配符号*，无需罗列全部授权项。
  roles.[N].policy.Statement.[N].Effect
    string    作用。包含两种：允许（Allow）和拒绝（Deny），既有Allow又有Deny的授权语句时，遵循Deny优先的原则。
  roles.[N].policy.Statement.[N].Condition.{*}.{*}.[N]
    array<string>    -
  roles.[N].policy.Statement.[N].Resource
    object    资源。规则如下：
    > - 可填 * 的五段式：<service-name>:<region>:<account-id>:<resource-type>:<resource-path>，例："obs:*:*:bucket:*"。
    > - region字段为*或用户可访问的region。service必须存在且resource属于对应service。
  total_number
    integer    返回自定义策略的总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/roles?domain_id=d78cbac186b744899480f25bd022f468"
  },
  "roles": [
    {
      "catalog": "CUSTOMED",
      "created_time": "1579229246886",
      "description": "IAMDescription",
      "description_cn": "中文描述",
      "display_name": "IAMCloudServicePolicy",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "93879fd90f1046f69e6e0b31c94d2615",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/roles/93879fd90f1046f69e6e0b31c94d2615"
      },
      "name": "custom_d78cbac186b744899480f25bd022f468_1",
      "policy": {
        "Statement": [
          {
            "Action": [
              "obs:bucket:GetBucketAcl"
            ],
            "Condition": {
              "StringStartWith": {
                "g:ProjectName": [
                  "cn-north-1"
                ]
              }
            },
            "Effect": "Allow",
            "Resource": [
              "obs:*:*:bucket:*"
            ]
          }
        ],
        "Version": "1.1"
      },
      "type": "AX",
      "updated_time": "1579229246886"
    },
    {
      "catalog": "CUSTOMED",
      "created_time": "1579229242358",
      "description": "IAMDescription",
      "description_cn": "中文描述",
      "display_name": "IAMAgencyPolicy",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "f67224e84dc849ab954ce29fb4f47f8e",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/roles/f67224e84dc849ab954ce29fb4f47f8e"
      },
      "name": "custom_d78cbac186b744899480f25bd022f468_0",
      "policy": {
        "Statement": [
          {
            "Action": [
              "iam:agencies:assume"
            ],
            "Effect": "Allow",
            "Resource": {
              "uri": [
                "/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"
              ]
            }
          }
        ],
        "Version": "1.1"
      },
      "type": "AX",
      "updated_time": "1579229242358"
    }
  ],
  "total_number": 300
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
