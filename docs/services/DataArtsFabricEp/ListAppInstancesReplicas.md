# ListAppInstancesReplicas

查询appInstance副本列表

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/apps/instances/replicas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    optional    string    query    端点ID
  --engine_id
    optional    string    query    副本所在的引擎id
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --migrate_status
    optional    string    query    serviceInstance状态。migrating-迁移中，created-新建，migrated-迁移完成，migratefail-迁移失败。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
```

## 请求示例

1. 执行 `hcloud DataArtsFabricEp ListAppInstancesReplicas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListAppInstancesReplicas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "endpoint_id": "value",
    "engine_id": "value",
    "limit": 1,
    "migrate_status": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsFabricEp ListAppInstancesReplicas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_instance_replicas": [
    {
      "app_instance_id": "string",
      "engine_instance_id": "string",
      "id": "string",
      "migrate_status": "string"
    }
  ],
  "total": 10000
}
```

## 常见错误码

该云服务暂无内置错误码数据。
