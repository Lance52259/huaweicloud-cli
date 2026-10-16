# UpdateAgencyCustomPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改委托自定义策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH 01 /v3.0/OS-ROLE/roles/{{role_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --role_id
    required    string    path    待修改的自定义策略ID，获取方式请参见：[自定义策略ID](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=ListCustomPolicies)。
  --role.description
    required    string    body    自定义策略的描述信息。
  --role.display_name
    required    string    body    自定义策略展示名。
  --role.policy.Statement.[N].Action.[N]
    required    array<string>    body    授权项，指对资源的具体操作权限。
    > - 当自定义策略为委托自定义策略时，该字段值为：``` "Action": ["iam:agencies:assume"]```。
  --role.policy.Statement.[N].Effect
    required    string    body    作用。包含两种：允许（Allow）和拒绝（Deny），既有Allow又有Deny的授权语句时，遵循Deny优先的原则。
  --role.policy.Version
    required    string    body    权限版本号，创建自定义策略时，该字段值填为“1.1”。
    > - 1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    > - 1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  --role.type
    required    string    body    自定义策略的显示模式。
    > - AX表示在domain层显示。
    > - XA表示在project层显示。
    > - 自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）。
  --role.description_cn
    optional    string    body    自定义策略的中文描述信息。
  --role.policy.Statement.[N].Resource.uri.[N]
    optional    array<string>    body    委托资源的URI。格式为：/iam/agencies/委托ID。例：
    ```
    "uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]
    ```
```

## 请求示例

1. 执行 `hcloud IAM UpdateAgencyCustomPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateAgencyCustomPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "role": {
      "description": "value",
      "description_cn": "value",
      "display_name": "value",
      "policy": {
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "value",
            "Resource": {
              "uri": [
                {}
              ]
            }
          }
        ],
        "Version": "value"
      },
      "type": "value"
    }
  },
  "path": {
    "role_id": "value"
  }
}
```

```bash
hcloud IAM UpdateAgencyCustomPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  role.catalog
    string    自定义策略所在目录。
  role.display_name
    string    自定义策略展示名。
  role.description
    string    自定义策略的描述信息。
  role.links.self
    string    资源链接地址。
  role.policy.Version
    string    权限版本号，创建自定义策略时，该字段值填为“1.1”。
    > - 1.0：系统预置的角色。以服务为粒度，提供有限的服务相关角色用于授权。
    > - 1.1：策略。IAM最新提供的一种细粒度授权的能力，可以精确到具体服务的操作、资源以及请求条件等。
  role.policy.Statement.[N].Action.[N]
    array<string>    授权项，指对资源的具体操作权限。
    > - 当自定义策略为委托自定义策略时，该字段值为：``` "Action": ["iam:agencies:assume"]```。
  role.policy.Statement.[N].Effect
    string    作用。包含两种：允许（Allow）和拒绝（Deny），既有Allow又有Deny的授权语句时，遵循Deny优先的原则。
  role.policy.Statement.[N].Resource.uri.[N]
    array<string>    委托资源的URI。格式为：/iam/agencies/委托ID。例：
    ```
    "uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]
    ```
  role.description_cn
    string    自定义策略的中文描述信息。
  role.domain_id
    string    自定义策略所属账号ID。
  role.type
    string    自定义策略的显示模式。
    > - AX表示在domain层显示。
    > - XA表示在project层显示。
    > - 自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）。
  role.id
    string    自定义策略ID。
  role.name
    string    自定义策略名。
  role.updated_time
    string    自定义策略更新时间。
  role.created_time
    string    自定义策略创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "role": {
    "catalog": "CUSTOMED",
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
    "type": "AX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
