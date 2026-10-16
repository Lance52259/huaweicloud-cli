# KeystoneListProjectsForUser

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询指定IAM用户的项目列表，或IAM用户查询自己的项目列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/users/{{user_id}}/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    待查询的IAM用户ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneListProjectsForUser/v3 --cli-profile=profileName --user_id=value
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
  projects.[N].is_domain
    boolean    false.
  projects.[N].description
    string    项目描述信息。
  projects.[N].links.self
    string    资源链接地址。
  projects.[N].links.previous
    string    前一邻接资源链接地址。
  projects.[N].links.next
    string    后一邻接资源链接地址。
  projects.[N].enabled
    boolean    项目是否可用。
  projects.[N].id
    string    项目ID。
  projects.[N].parent_id
    string    如果查询自己创建的项目，则此处返回所属区域的项目ID。
    
    如果查询的是系统内置项目，如cn-north-4，则此处返回账号ID。
  projects.[N].domain_id
    string    项目所属账号ID。
  projects.[N].name
    string    项目名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/users/7116d09f88fa41908676fdd4b039e95b/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1cd8ea9800ff02f26c003d9336648",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/06f1cd8ea9800ff02f26c003d9336648"
      },
      "name": "cn-southwest-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "babf0605d15b4f9fbcacc6a8ee0f8d84",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/babf0605d15b4f9fbcacc6a8ee0f8d84"
      },
      "name": "MOS",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
