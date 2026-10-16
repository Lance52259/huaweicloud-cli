# BatchResizePoolNodes

节点规格变更接口用于调整指定节点的规格（如步长），例如将节点从8节点超节点扩容到16节点超节点。该接口适用于以下场景：当需要根据业务需求调整节点的资源容量、优化资源利用率或进行系统升级时，用户可通过此接口变更节点的规格。使用该接口的前提条件是节点已创建且处于可变更状态，目标规格在支持范围内，且用户具有管理员权限。规格变更完成后，节点的资源容量将按新规格调整，相关服务和配置将重新加载以适应新的规格。若节点不存在、节点状态不允许变更、目标规格不支持或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池ID。取值资源池详情的metadata.name字段。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --nodes.[N].batchUID
    optional    string    body    **参数解释**：节点批次ID，批次变更时需要，可以从节点的os.modelarts.node/batch.uid标签中获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --nodes.[N].deleteNodeNames.[N]
    optional    array<string>    body    **参数解释**：批次缩容场景，指定要缩容的节点名称列表。
    **约束限制**：不涉及。
  --source.creatingStep
    optional    object    body    **参数解释**：步长。
    **约束限制**：不涉及。
  --source.flavor
    optional    string    body    **参数解释**：规格。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --source.nodePool
    optional    string    body    **参数解释**：节点池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --target.creatingStep
    optional    object    body    **参数解释**：步长。
    **约束限制**：不涉及。
  --target.flavor
    optional    string    body    **参数解释**：规格。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --target.nodePool
    optional    string    body    **参数解释**：节点池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts BatchResizePoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchResizePoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nodes": [
      {
        "batchUID": "value",
        "deleteNodeNames": [
          {}
        ]
      }
    ],
    "source": {
      "creatingStep": "value",
      "flavor": "value",
      "nodePool": "value"
    },
    "target": {
      "creatingStep": "value",
      "flavor": "value",
      "nodePool": "value"
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts BatchResizePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
