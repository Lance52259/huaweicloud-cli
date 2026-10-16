# BatchLockPoolNodes

批量对节点功能上锁接口用于批量对指定节点的功能进行上锁操作，被上锁的功能在控制台将无法正常使用。该接口适用于以下场景：当需要临时禁用某些节点的功能以防止误操作、进行系统维护或测试时，用户可通过此接口批量对节点功能进行上锁。使用该接口的前提条件是节点功能已存在且用户具有管理员权限。上锁操作完成后，指定节点的功能将在控制台被禁用，无法进行相关操作。若节点功能不存在、用户无权限操作或请求参数无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-lock`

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
  --actions.[N]
    required    array<string>    body    **参数解释**：变更的功能类型。
    **约束限制**：不涉及。
  --nodeNames.[N]
    required    array<string>    body    **参数解释**：需要变更锁状态的节点名称列表。
    **约束限制**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts BatchLockPoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchLockPoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {}
    ],
    "nodeNames": [
      {}
    ]
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts BatchLockPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].name
    string    **参数解释**：解锁的资源池节点ID，取值自节点详情metadata.name字段的值。
    **取值范围**：不涉及。
  nodes.[N].status
    string    **参数解释**：资源池节点批量操作结果。
    **取值范围**：可选值如下：
    - failed：操作失败。
    - success：操作成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nodes": [
    {
      "name": "os-node-created-xzz78",
      "status": "success"
    }
  ]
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
