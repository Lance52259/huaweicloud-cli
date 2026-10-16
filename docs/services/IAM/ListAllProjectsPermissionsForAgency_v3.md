# ListAllProjectsPermissionsForAgency

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询委托所有项目服务权限列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-INHERIT/domains/{{domain_id}}/agencies/{{agency_id}}/roles/inherited_to_projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_id
    required    string    path    委托ID，获取方式请参见：[获取委托名、委托ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM ListAllProjectsPermissionsForAgency/v3 --cli-profile=profileName --agency_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roles.[N].id
    string    权限ID。
  roles.[N].links.self
    string    资源链接地址。
  roles.[N].name
    string    权限名。
  links.self
    string    资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "self": "https://internal.iam.ctcclouddev.com/v3.0/OS-INHERIT/domains/05b09b4723001dc90f27c0008f8b15a0/agencies/08c6652e86801d234f01c00078308dd7/roles/inherited_to_projects"
  },
  "roles": [
    {
      "id": "04570dfe267c45a3940e1ae9de868282",
      "links": {
        "self": "https://internal.iam.ctcclouddev.com/v3/roles/04570dfe267c45a3940e1ae9de868282"
      },
      "name": "system_all_154"
    },
    {
      "id": "1bf20f1adba94747a6e02e1be3810067",
      "links": {
        "self": "https://internal.iam.ctcclouddev.com/v3/roles/1bf20f1adba94747a6e02e1be3810067"
      },
      "name": "test1_admin"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
