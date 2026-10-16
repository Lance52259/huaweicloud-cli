# ListImageServers

查询镜像实例列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/image-servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID(字段为空或者0表示使用默认default企业项目)。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --server_id
    optional    string    query    镜像实例唯一标识。
  --server_name
    optional    string    query    镜像实例名称，支持部分匹配。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListImageServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListImageServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "server_id": "value",
    "server_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListImageServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    实例的唯一标识。
  items.[N].name
    string    镜像实例名称。
  items.[N].description
    string    描述。
  items.[N].image_ref.id
    string    镜像源的唯一标识。
  items.[N].image_ref.image_type
    string    镜像源的镜像类型:
    * `gold` - 云市场镜像
    * `public` - 公共镜像
    * `private` - 私有镜像
    * `shared` - 共享镜像
    * `other` - 其他
  items.[N].image_ref.spce_code
    string    镜像源的规格编码，对于`gold`镜像类型，这个值是的必须项。
  items.[N].image_ref.product_id
    string    镜像源的产品ID，对于`gold`镜像类型，这个值是的必须项。
  items.[N].server_group_id
    string    APS服务器组ID。
  items.[N].app_group_id
    string    应用组ID。
  items.[N].server_id
    string    APS实例ID。
  items.[N].instance_id
    string    ECS服务器ID。
  items.[N].image_id
    string    镜像产物唯一标识。
  items.[N].status
    string    镜像实例的状态:
    * 'CREATING' - 实例创建中
    * 'ACTIVE' - 实例正常运行
    * 'BUILDING' - 镜像创建中
    * 'BUILT' - 镜像任务结束
    * 'ERROR' - 实例处于异常
    * 'DELETING' - 实例删除中
    * 'NULL' - 未设置
  items.[N].authorize_accounts.[N].account
    string    用户(组)。
  items.[N].authorize_accounts.[N].account_type
    string    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  items.[N].authorize_accounts.[N].domain
    string    域名称。
  items.[N].create_time
    string    镜像实例创建时间。
  items.[N].update_time
    string    更新时间。
  items.[N].enterprise_project_id
    string    企业项目ID,仅企业项目需配置(字段为空或者0表示使用默认default企业项目)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "app_group_id": "",
      "authorize_accounts": [
        {
          "account": "user0012",
          "account_type": "USER"
        }
      ],
      "create_time": "2024-05-07T07:54:21.009Z",
      "description": "A test of creating an image instance.",
      "enterprise_project_id": "0",
      "id": "697612196993040384",
      "image_id": "",
      "image_ref": {
        "id": "da02e5ca-c6ec-4685-8ecb-f116bb5bdd2c",
        "image_type": "gold",
        "product_id": "",
        "spce_code": "90a6e84bb3e822fe54999b6be5bbae1e"
      },
      "instance_id": "",
      "name": "test_instance_1",
      "server_group_id": "dae99966-76c4-4995-adaf-e8e2ab36869a",
      "server_id": "",
      "status": "CREATING",
      "update_time": "2024-05-07T07:54:22.329Z"
    },
    {
      "app_group_id": "627991243116249088",
      "authorize_accounts": [
        {
          "account": "user001",
          "account_type": "USER"
        }
      ],
      "create_time": "2023-10-28T04:58:34.058Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "627989489700044800",
      "image_id": "",
      "image_ref": {
        "id": "da02e5ca-c6ec-4685-8ecb-f116bb5bdd2c",
        "image_type": "gold",
        "product_id": "",
        "spce_code": "90a6e84bb3e822fe54999b6be5bbae1e"
      },
      "instance_id": "989e6391-43b5-49a7-a684-6c36e7ad714a",
      "name": "test_instance_2",
      "server_group_id": "898dda82-4d61-4c3d-bff2-679e61cd34f3",
      "server_id": "wksapp-08722b58-6900-4c03-bfc0-99e1a056b8ad",
      "status": "ACTIVE",
      "update_time": "2023-10-28T05:05:33.826Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
