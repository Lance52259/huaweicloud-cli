# ListCentralNetworkPolicies

查询所有版本的中心网络策略列表。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --id.[N]
    optional    array<string>    query    根据ID查询，可查询多个ID。
  --is_applied
    optional    boolean    query    是否被应用。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --sort_dir
    optional    string    query    指定排序是升序还是降序（asc为升序，desc为降序）。
  --sort_key
    optional    string    query    排序字段。
  --state.[N]
    optional    array<string>    query    根据状态查询，可查询多个状态。
  --version.[N].version
    optional    integer    body    版本标识符
```

## 请求示例

1. 执行 `hcloud CC ListCentralNetworkPolicies/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworkPolicies/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "version": [
      {
        "version": 1
      }
    ]
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  },
  "query": {
    "id.[N]": [
      "value1"
    ],
    "is_applied": true,
    "limit": 1,
    "marker": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListCentralNetworkPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "central_network_policies": [
    {
      "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "created_at": "2023-10-09T06:22:40.857Z",
      "document": {
        "default_plane": "default-plane",
        "er_instances": [
          {
            "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "planes": [
          {
            "associate_er_tables": [
              {
                "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
                "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
                "project_id": "XXX",
                "region_id": "region-abc"
              }
            ],
            "name": "default-plane"
          }
        ]
      },
      "document_template_version": "2022.08.30",
      "domain_id": "XXX",
      "id": "f03478aa-3975-4ca7-9fb2-b49428a01636",
      "is_applied": true,
      "state": "AVAILABLE",
      "version": 1
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "76bfd2b0d492d0e479fbbd3981869c12"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
