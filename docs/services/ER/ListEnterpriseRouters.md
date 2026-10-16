# ListEnterpriseRouters

查询企业路由器列表

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id.[N]
    optional    array<string>    query    企业项目ID
  --id.[N]
    optional    array<string>    query    根据资源ID查询，可同时查询多个。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --owned_by_self
    optional    boolean    query    过滤资源是否属于当前租户；取值为true时，只查属于当前租户的资源，不包括共享资源；为false时，查询当前租户及共享给该租户的资源；
  --resource_id.[N]
    optional    array<string>    query    连接对应的资源ID列表
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key.[N]
    optional    array<string>    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state.[N]
    optional    array<string>    query    企业路由器实例状态
```

## 请求示例

1. 执行 `hcloud ER ListEnterpriseRouters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListEnterpriseRouters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "owned_by_self": true,
    "resource_id.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListEnterpriseRouters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "asn": 64512,
      "auto_accept_shared_attachments": false,
      "availability_zone_ids": [
        "az1",
        "az2"
      ],
      "created_at": "2019-09-06 02:11:13Z",
      "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "description": "this is my first enterprise router",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": 0,
      "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
      "name": "my_er",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "updated_at": "2019-09-06 02:11:13Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
