# CreateAppInstanceReplicas

在指定的引擎实例创建appinstance副本

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/apps/instances/replicas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    required    string    body    endpoint ID。表示要迁移的app instance（推理服务实例）对应的endpoint
  --engine_instance_id
    required    string    body    要迁移app instance副本到的引擎实例ID
  --app_instance_ids.[N]
    optional    array<string>    body    要迁移的app instance的ID列表。若不设置此参数，则批量迁移endpoint下的所有app instance。
```

## 请求示例

1. 执行 `hcloud DataArtsFabricEp CreateAppInstanceReplicas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp CreateAppInstanceReplicas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_instance_ids": [
      {}
    ],
    "endpoint_id": "value",
    "engine_instance_id": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsFabricEp CreateAppInstanceReplicas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
