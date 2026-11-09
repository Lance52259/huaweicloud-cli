# AcceptScheduledEvent

计划事件授权接口用于为指定的计划事件分配或调整权限。该接口适用于以下场景：当创建新的计划事件、调整现有计划事件的权限设置或变更权限分配时，用户可通过此接口为指定的计划事件授予或修改权限。使用该接口的前提条件是计划事件已存在且用户具有管理员权限。授权操作完成后，计划事件的权限设置将被更新，相关变更将被记录以便审计。若计划事件不存在、用户无权限操作或授权信息格式不正确，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/scheduled-events/{{event_id}}/accept`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    path    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 
    **约束限制**：不涉及。 
    **取值范围**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **默认取值**：不涉及。
  --workspaceId
    optional    string    query    **参数解释**：工作空间ID，默认值为0，取值于查询workspaces列表的接口的id字段。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度小于63个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --instanceId.[N]
    optional    array<string>    body    **参数解释**：授权节点ID列表。授权重部处理时可选填,支持填入单个故障节点ID。
    **约束限制**：不涉及。
    **取值范围**：计划事件故障节点列表。
    **默认取值**：不填表示授权所有节点。
  --notBefore
    optional    string    body    **参数解释**：计划执行开始时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    **约束限制**：不涉及。
    **取值范围**：大于当前时间。
    **默认取值**：不填表示立即执行。
  --redeployConfig.autoFlow
    optional    boolean    body    静默修复开关。开启autoFlow开关时，如重部署失败系统将自动流转至"系统维护"或发起"二次重部署"，该过程自动授权，无需二次授权。
  --redeployConfig.type
    optional    string    body    节点的重部署类型。若节点状态为不可用，将无法进行SOFT模式，只能进行HARD模式，HARD模式包含节点重置操作，会导致本地盘及云盘上的全部数据丢失，请谨慎操作。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts AcceptScheduledEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts AcceptScheduledEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instanceId": [
      {}
    ],
    "notBefore": "2025-09-15T07:02:30Z",
    "redeployConfig": {
      "autoFlow": false,
      "type": "SOFT"
    }
  },
  "path": {
    "event_id": "value",
    "project_id": "value"
  },
  "query": {
    "workspaceId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts AcceptScheduledEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **取值范围**：不涉及。
  catalog
    string    **参数解释**：事件分类。
    **取值范围**：不涉及。
  isHyperNode
    string    **参数解释**：超节点标识。
    **约束限制**：不涉及。
    **取值范围**：true / false
    **默认取值**：false
  type
    string    **参数解释**：事件类型。
    **取值范围**：可选值如下：
    - system-maintenance：系统维护
    - localdisk-recovery：本地盘恢复
    - node_reboot：节点重启
    - operation-request：运维授权
    - node_maintenance：超节点维护
    - node_redeploy：超节点重部署
    - node_localdisk_recovery 超节点本地盘恢复
  description
    string    **参数解释**：对计划事件的描述信息。系统自动生成。
    **取值范围**：不涉及。
  state
    string    **参数解释**：事件状态。
    **取值范围**：可选择值如下：
    - inquiring: 待授权
    - scheduled: 待执行
    - executing: 执行中
    - completed: 执行成功
    - failed: 执行失败
    - canceled: 取消
    - part-completed: 部分成功
  publishTime
    string    **参数解释**：事件发布时间。
    **取值范围**：不涉及。
  startTime
    string    **参数解释**：事件开始时间。
    **取值范围**：不涉及。
  finishTime
    string    **参数解释**：事件完成时间。
    **取值范围**：不涉及。
  notBefore
    string    **参数解释**：事件计划执行开始时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
  probeMsg
    string    **参数解释**：提示信息。
    **取值范围**：不涉及。
  executeOptions.serialNumber
    string    **参数解释**：序列号。
  redeployType.[N]
    array<string>    **参数解释**：节点重部署类型列表，标识该计划事件支持的重部署方式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - SOFT：表示支持重部署
    - HARD：表示支持强制重部署
    **默认取值**：不涉及。
  autoRecoveryCheckTime
    string    **参数解释**：事件系统自动授权执行时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
  nodes.[N].eventId
    string    **参数解释**：Iaas计划事件Id。
    **取值范围**：不涉及。
  nodes.[N].isFaultNode
    boolean    **参数解释**：是否故障节点。
    **取值范围**：不涉及。
  nodes.[N].nodeName
    string    **参数解释**：节点名称。
    **取值范围**：不涉及。
  nodes.[N].instanceId
    string    **参数解释**：节点ID。
    **取值范围**：不涉及。
  nodes.[N].instanceType
    string    **参数解释**：实例类型。
    **取值范围**：不涉及。
  nodes.[N].underLyingInstanceId
    string    **参数解释**：底层实例Id。
    **取值范围**：不涉及。
  nodes.[N].flavorSupportRedeploy
    boolean    **参数解释**：节点规格是否支持重部署。
    **取值范围**：不涉及。
  nodes.[N].poolName
    string    **参数解释**：资源池名称。
    **取值范围**：不涉及。
  nodes.[N].poolDisplayName
    string    **参数解释**：资源池显示名称。
    **取值范围**：不涉及。
  nodes.[N].state
    string    **参数解释**：Iaas计划事件状态。
    **取值范围**：不涉及。
  nodes.[N].publishTime
    string    **参数解释**：Iaas事件发布时间。
    **取值范围**：不涉及。
  nodes.[N].startTime
    string    **参数解释**：Iaas事件开始时间。
    **取值范围**：不涉及。
  nodes.[N].finishTime
    string    **参数解释**：Iaas事件完成时间。
    **取值范围**：不涉及。
  nodes.[N].jobProgress
    string    **参数解释**：重部署进度。
    **取值范围**：不涉及。
  instanceId
    string    **参数解释**：节点ID。计算服务系统自动生成的实例ID，长度小于63。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].InstanceId。
  nodeName
    string    **参数解释**：节点名称，取值自节点详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].nodeName。
  instanceType
    string    **参数解释**：节点类型归属。
    **取值范围**可选择值如下：
    - devserver：lite-server节点 
    - lite-cluster lite池 
    - standard 标准池
    **约束限制**：待废弃: 请使用 nodes[0].instanceType。
  underLyingInstanceId
    string    **参数解释**：超节点场景对应ECS服务器ID。计算服务系统自动生成的实例ID，长度小于63。 
    **取值范围**：超节点涉及, snt9b 不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].underLyingInstanceId。
  flavorSupportRedeploy
    boolean    **参数解释**：规格是否支持重部署。
    **取值范围**：true/false。
    **约束限制**：待废弃: 请使用 nodes[0].flavorSupportRedeploy。
  poolName
    string    **参数解释**：资源池名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].poolName。
  poolDisplayName
    string    **参数解释**：资源池对外显示的名称, lite-cluster、standard才具有，取值自资源池详情的metadata.labels字段。只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].poolDisplayName。
  jobProgress
    string    **参数解释**：重部署执行的实时进度信息，系统自动生成。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].jobProgress。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "autoRecoveryCheckTime": "string",
  "catalog": "software",
  "description": "string",
  "executeOptions": {
    "serialNumber": "string"
  },
  "finishTime": "string",
  "flavorSupportRedeploy": true,
  "id": "event-001",
  "instanceId": "string",
  "instanceType": "devserver",
  "isHyperNode": "string",
  "jobProgress": "string",
  "nodeName": "string",
  "nodes": [
    {
      "eventId": "string",
      "finishTime": "string",
      "flavorSupportRedeploy": true,
      "instanceId": "string",
      "instanceType": "string",
      "isFaultNode": true,
      "jobProgress": "string",
      "nodeName": "string",
      "poolDisplayName": "string",
      "poolName": "string",
      "publishTime": "string",
      "startTime": "string",
      "state": "string",
      "underLyingInstanceId": "string"
    }
  ],
  "notBefore": "string",
  "poolDisplayName": "string",
  "poolName": "string",
  "probeMsg": "string",
  "publishTime": "string",
  "redeployType": [
    "string"
  ],
  "startTime": "string",
  "state": "inquiring",
  "type": "system-maintenance",
  "underLyingInstanceId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
