# BatchResetPoolNodes

重置节点接口用于将指定节点恢复到初始状态，清除节点上的数据和配置。该接口适用于以下场景：当节点出现故障、配置错误、需要重新部署或进行系统恢复时，用户可通过此接口重置节点，使其恢复到出厂或初始状态。使用该接口的前提条件是节点已存在且用户具有管理员权限。重置操作完成后，节点上的所有数据和配置将被清除，节点将被重新启动并恢复到初始状态。若节点不存在、用户无权限操作或节点处于不可重置状态（如正在运行任务），接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-reset`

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
  --nodeNames.[N]
    required    array<string>    body    **参数解释**：需要重置的节点名称列表。
    **约束限制**：不涉及。
  --rollingConfig.maxUnavailable
    required    integer    body    **参数解释**：滚动重置的节点数量或者节点比例, 当strategy为RollingByNumber时,表示允许同时重置的节点数量, 当strategy为RollingByPercent时,表示允许同时重置的最大节点比例。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --rollingConfig.strategy
    required    string    body    **参数解释**：滚动策略。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - RollingByNumber：表示按节点数量设置最大同时重置节点数量，例如10，表示单次最多重置10个节点
    - RollingByPercent：表示按百分比设置最大同时重置节点数量。例如10，表示单次最多重置10%的节点
    **默认取值**：不涉及。
  --nodeConfig.imageId
    optional    string    body    **参数解释**：节点的镜像ID。
    **约束限制**：不涉及。
  --nodeConfig.imageType
    optional    string    body    **参数解释**：节点的镜像类型。
    **约束限制**：不涉及。
  --nodeConfig.name
    optional    string    body    **参数解释**：节点的镜像名称，如果os字段不设置才取此字段的值。
    **约束限制**：不涉及。
  --nodeConfig.os
    optional    string    body    **参数解释**：节点的镜像名称，如果不设置则取name字段的值
    **约束限制**：不涉及。
  --nodeConfig.runtime
    optional    string    body    **参数解释**：节点的容器运行时。
    **约束限制**：不涉及。
    **取值范围**：只能是[docker, containerd]其中一个。
```

## 请求示例

1. 执行 `hcloud ModelArts BatchResetPoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchResetPoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nodeConfig": {
      "imageId": "value",
      "imageType": "value",
      "name": "value",
      "os": "value",
      "runtime": "value"
    },
    "nodeNames": [
      {}
    ],
    "rollingConfig": {
      "maxUnavailable": 1,
      "strategy": "value"
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts BatchResetPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：异步任务的ID。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f234a869-f8ee-4b51-8255-3cbede368aba"
}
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
