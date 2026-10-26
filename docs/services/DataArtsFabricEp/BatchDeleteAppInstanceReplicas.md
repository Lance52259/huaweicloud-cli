# BatchDeleteAppInstanceReplicas

在指定的引擎实例创建appinstance副本

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/apps/instances/replicas/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    required    string    body    endpoint ID。
  --engine_instance_id
    required    string    body    要删除的app instance副本所在的引擎实例ID
  --app_instance_replica_ids.[N]
    optional    array<string>    body    要删除的app instance副本的ID列表。若不设置此参数，则批量删除endpoint下的所有app instance对应的副本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp BatchDeleteAppInstanceReplicas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp BatchDeleteAppInstanceReplicas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_instance_replica_ids": [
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp BatchDeleteAppInstanceReplicas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
