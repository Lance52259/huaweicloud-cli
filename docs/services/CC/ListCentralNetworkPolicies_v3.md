# ListCentralNetworkPolicies

查询所有版本的中心网络策略列表。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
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
  --state
    optional    array    query    根据状态查询，可查询多个状态。
  --version
    optional    array    query    根据版本查询，可查询多个版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCentralNetworkPolicies/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworkPolicies/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "is_applied": [
      true
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "sort_dir": "asc",
    "sort_key": "id",
    "state": [
      "available"
    ],
    "version": [
      1
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCentralNetworkPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  central_network_policies.[N]
    array<string>    中心网络策略详情。
```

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
