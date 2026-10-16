# KeystoneListFederationProjects

该接口可以用于查询联邦用户可以访问的项目列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。
> - 推荐使用[查询IAM用户可以访问的项目列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=KeystoneListAccessibleProjectsToUser)，该接口可以返回相同的响应格式。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneListFederationProjects/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  projects.[N].is_domain
    boolean    false.
  projects.[N].description
    string    项目描述信息。
  projects.[N].links.self
    string    资源链接地址。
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
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1cbbaf280106b2f14c00313a9d065",
      "is_domain": false,
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/projects/06f1cbbaf280106b2f14c00313a9d065"
      },
      "name": "af-south-1",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "065a7c66da0010992ff7c0031e5a5e7d",
      "is_domain": false,
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/projects/065a7c66da0010992ff7c0031e5a5e7d"
      },
      "name": "cn-east-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
