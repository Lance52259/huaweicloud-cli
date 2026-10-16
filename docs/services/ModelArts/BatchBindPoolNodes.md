# BatchBindPoolNodes

批量为节点绑定逻辑子池接口用于在物理专属池开启节点绑定功能时，对逻辑子池中的节点进行逻辑子池的换绑操作。该接口适用于以下场景：当需要重新分配资源、调整业务负载或优化资源使用效率时，用户可通过此接口将指定节点从当前逻辑子池迁移到另一个逻辑子池。使用该接口的前提条件是物理专属池已开启节点绑定功能，且目标逻辑子池已存在并具备足够的资源容量。绑定操作完成后，节点将从原逻辑子池解绑并绑定到目标逻辑子池，原逻辑子池的节点数减少，目标逻辑子池的节点数增加。若节点未绑定到任何逻辑子池、目标逻辑子池不存在或资源不足，或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-bind`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**： 资源池ID。取值资源池详情的metadata.name字段。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --nodes.[N].name
    required    string    body    **参数解释**：换绑的节点的名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --drain
    optional    boolean    body    **参数解释**：是否对换绑的节点进行排水。
    **约束限制**：不涉及。
    **取值范围**：
    - true：排水
    - false：不排水
    **默认取值**：不涉及。
  --nodes.[N].quotaName
    optional    string    body    **参数解释**：节点绑定的逻辑子池的ID。值为空则节点不绑定任何逻辑子池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts BatchBindPoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchBindPoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "drain": true,
    "nodes": [
      {
        "name": "value",
        "quotaName": "value"
      }
    ]
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts BatchBindPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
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
