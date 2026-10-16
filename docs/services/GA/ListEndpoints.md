# ListEndpoints

查询终端节点组下终端节点列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_group_id
    required    string    path    终端节点组ID。
  --id
    optional    string    query    资源ID。
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --status
    optional    string    query    配置状态，可选范围:
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
```

## 请求示例

1. 执行 `hcloud GA ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "endpoint_group_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

```bash
hcloud GA ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "created_at": "2019-01-08T01:21:37.151Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "health_state": "HEALTHY",
      "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
      "ip_address": "208.182.11.121",
      "resource_id": "08155cd2-5897-49be-933f-eec757fd4010",
      "resource_type": "EIP",
      "status": "ACTIVE",
      "updated_at": "2019-01-08T01:21:37.151Z",
      "weight": 10
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
