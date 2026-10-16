# BatchUpdatePoolNodes

批量更新节点接口用于同时修改多个节点的配置或属性，支持批量操作时各节点独立执行更新流程。该接口适用于以下场景：当用户需统一升级节点软件版本、批量处理选中节点的资源标签、调整资源分配策略、应用安全补丁或同步配置变更时，可通过此接口批量更新目标节点，确保每个节点的更新过程互不影响。使用该接口的前提条件包括：目标节点已存在且用户具备管理员权限，节点需处于可操作状态（如非锁定或维护中），批量操作时需提供有效的节点列表及更新参数（如配置项、版本号等）作为输入。操作完成后，指定节点将应用新配置并更新状态为可用，原有配置将被覆盖。若节点不存在、用户权限不足、节点状态异常（如正在维护）、更新参数不合规或输入参数缺失，接口将返回对应错误信息（如404未找到节点、403权限拒绝、400参数校验失败等）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-update`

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
  --action
    required    string    body    **参数解释**：节点更新的类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - openHaRedundant：开启节点的高可用冗余标签
    - closeHaRedundant：关闭节点的高可用冗余标签
    - createTags：批量添加节点资源标签
    - deleteTags：批量删除节点资源标签
    **默认取值**：不涉及。
  --nodeNames.[N]
    required    array<string>    body    **参数解释**：需要更新的节点名称列表。
    **约束限制**：不涉及。
  --driver.updateStrategy
    optional    string    body    **参数解释**：节点驱动升级策略。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --driver.version
    optional    string    body    **参数解释**：节点上驱动的版本号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --haRedundantEffect
    optional    string    body    **参数解释**：高可用冗余标签效果。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - NoSchedule：禁止调度
    - NoExecute：禁止执行。
    **默认取值**：NoSchedule。
  --tags.[N].key
    optional    string    body    **参数解释**：键。标签的键可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格，且不能以_sys_开头。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：值。标签的值可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts BatchUpdatePoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchUpdatePoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "driver": {
      "updateStrategy": "value",
      "version": "value"
    },
    "haRedundantEffect": "value",
    "nodeNames": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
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
hcloud ModelArts BatchUpdatePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  successNodeNames.[N]
    array<string>    **参数解释**：更新成功的节点名称列表。
  failNodeNames.[N]
    array<string>    **参数解释**：更新失败的节点名称列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "successNodeNames": [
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
