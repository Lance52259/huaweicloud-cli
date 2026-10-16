# KeystoneListProjects

该接口可以用于查询指定条件下的项目列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    项目所属账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --enabled
    optional    boolean    query    项目是否启用。
  --is_domain
    optional    boolean    query    该字段无需填写。
  --name
    optional    string    query    项目名称，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --page
    optional    integer    query    分页查询时数据的页数，查询值最小为1。需要与per_page同时存在。
  --parent_id
    optional    string    query    如果查询自己创建的项目，则此处应填为所属区域的项目ID。
    
    如果查询的是系统内置项目，如cn-north-4，则此处应填为账号ID。
    
    获取项目ID和账号ID，请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --per_page
    optional    integer    query    分页查询时每页的数据个数，取值范围为[1,5000]。需要与page同时存在。
```

## 请求示例

1. 执行 `hcloud IAM KeystoneListProjects/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneListProjects/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "enabled": true,
    "is_domain": true,
    "name": "value",
    "page": 1,
    "parent_id": "value",
    "per_page": 1
  }
}
```

```bash
hcloud IAM KeystoneListProjects/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "self": "https://iam.huaweicloud.com/v3/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1c15e6f0010672f86c003006c5f17",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/06f1c15e6f0010672f86c003006c5f17"
      },
      "name": "ap-southeast-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "065a7c66da0010992ff7c0031e5a5e7d",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/065a7c66da0010992ff7c0031e5a5e7d"
      },
      "name": "cn-east-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
