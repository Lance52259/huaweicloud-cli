# ListWksEdgeSites

查询边缘小站列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/wks-edge-sites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    string    query    根据边缘可用区ID查询。
  --limit
    optional    integer    query    每页数量，范围0-1000，默认1000。
  --name
    optional    string    query    根据边缘小站名称查询。
  --offset
    optional    integer    query    偏移量，默认0。
  --status
    optional    string    query    根据边缘小站部署状态查询。
```

## 请求示例

1. 执行 `hcloud Workspace ListWksEdgeSites --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListWksEdgeSites --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud Workspace ListWksEdgeSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  wks_edge_sites.[N].id
    string    边缘小站id。
  wks_edge_sites.[N].name
    string    边缘小站名称。
  wks_edge_sites.[N].description
    string    边缘小站描述。
  wks_edge_sites.[N].availability_zone_id
    string    边缘小站的可用区ID。
  wks_edge_sites.[N].address
    string    部署位置。
  wks_edge_sites.[N].status
    string    边缘小站的部署状态。
    - initial：待部署。
    - deploying：部署中。
    - available：可用。
    - unavailable：不可用。
  wks_edge_sites.[N].created_at
    string    边缘小站创建时间。
  wks_edge_sites.[N].updated_at
    string    边缘小站更新时间。
  wks_edge_sites.[N].cpu_usage_rate
    number    cpu使用率。
  wks_edge_sites.[N].memory_usage_rate
    number    内存使用率。
  wks_edge_sites.[N].capacity_usage_rate
    number    存储使用率。
  wks_edge_sites.[N].site_info.id
    string    云桌面边缘小站id。
  wks_edge_sites.[N].site_info.status
    string    云办公服务的状态。
    - PREPARING：准备开通。
    - SUBSCRIBING：开通中。
    - SUBSCRIBED：已开通。
    - SUBSCRIPTION_FAILED：开通失败。
    - DEREGISTERING：销户中。
    - DEREGISTRATION_FAILED：销户失败。
    - CLOSED：已销户未开通。
  total_count
    integer    站点总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 0,
  "wks_edge_sites": [
    {
      "address": "string",
      "availability_zone_id": "string",
      "capacity_usage_rate": 0,
      "cpu_usage_rate": 0,
      "created_at": "string",
      "description": "string",
      "id": "string",
      "memory_usage_rate": 0,
      "name": "string",
      "site_info": {
        "id": "string",
        "status": "string"
      },
      "status": "string",
      "updated_at": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
