# AcceptScheduledEvent

计划事件授权接口用于为指定的计划事件分配或调整权限。该接口适用于以下场景：当创建新的计划事件、调整现有计划事件的权限设置或变更权限分配时，用户可通过此接口为指定的计划事件授予或修改权限。使用该接口的前提条件是计划事件已存在且用户具有管理员权限。授权操作完成后，计划事件的权限设置将被更新，相关变更将被记录以便审计。若计划事件不存在、用户无权限操作或授权信息格式不正确，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/scheduled-events/{{event_id}}/accept`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    path    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。
    **约束限制**：不涉及。
    **取值范围**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63
    **默认取值**：不涉及。
  --workspaceId
    optional    string    query    **参数解释**：工作空间ID，默认值为0，取值于查询workspaces列表的接口的id字段。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度小于63个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --notBefore
    optional    string    body    **参数解释**：计划执行开始时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    **约束限制**：不涉及。
    **取值范围**：大于当前时间。
    **默认取值**：不填表示立即执行。
  --redeployConfig.autoFlow
    optional    string    body    静默修复开关。开启autoFlow开关时，如重部署失败系统将自动流转至"系统维护"或发起"二次重部署"，并产生新的计划事件，该过程自动授权，无需二次授权
  --redeployConfig.type
    optional    string    body    节点的重部署类型。若节点状态为不可用，将无法进行SOFT模式，只能进行HARD模式，HARD模式包含节点重置操作，会导致本地盘及云盘上的全部数据丢失，请谨慎操作
```

## 请求示例

1. 执行 `hcloud ModelArts AcceptScheduledEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts AcceptScheduledEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "notBefore": "value",
    "redeployConfig": {
      "autoFlow": "value",
      "type": "value"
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

```bash
hcloud ModelArts AcceptScheduledEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **取值范围**：不涉及。
  catalog
    string    **参数解释**：事件分类。
    **取值范围**：可选值如下： - hardware：硬件维修。 - software：软件维修。
  type
    string    **参数解释**：事件类型。
    **取值范围**：可选值如下：
    - system-maintenance：系统维护
    - localdisk-recovery：本地盘恢复
    - node_reboot：节点重启
    - operation-request：运维授权
    - node_maintenance：超节点维护
    - node_redeploy：超节点重部署
    - node_localdisk_recovery 超节点本地盘恢复。
  description
    string    **参数解释**：对计划事件的描述信息。系统自动生成。
    **取值范围**：不涉及。
  state
    string    **参数解释**：事件状态。
    **取值范围**：可选择值如下：
    - inquiring: 待授权,
    - scheduled: 待执行,
    - executing: 执行中,
    - completed: 执行成功
    - failed: 执行失败
    - canceled: 取消
  instanceType
    string    **参数解释**：节点类型归属。
    **取值范围**可选择值如下：
    - devserver：lite-server节点
    - lite-cluster lite池
    - standard 标准池
  instanceId
    string    **参数解释**：服务器ID。计算服务系统自动生成的实例ID，长度小于63。
    **取值范围**：不涉及。
  nodeName
    string    **参数解释**：节点名称，取值自节点详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
  poolName
    string    **参数解释**：资源池名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
  poolDisplayName
    string    **参数解释**：资源池对外显示的名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **取值范围**：不涉及。
  publishTime
    string    **参数解释**：事件发布时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  startTime
    string    **参数解释**：事件开始时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  finishTime
    string    **参数解释**：事件完成时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  notBefore
    string    **参数解释**：事件计划执行开始时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **约束限制**：大于当前时间。
    **取值范围**：不涉及。
    **默认取值**：不填表示立即执行。
  probeMsg
    string    **参数解释**：提示信息。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  jobProgress
    string    **参数解释**：计划事件执行的实时进度信息，系统自动生成。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  redeployType.[N]
    array<string>    **参数解释**：节点的重部署类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：- HARD：表示支持强制重部署, - SOFT：表示支持重部署
    **默认取值**：不涉及。
  underLyingInstanceId
    string    **参数解释**：snt9b23 场景对应ECS服务器ID。计算服务系统自动生成的实例ID，长度小于63。 
    **取值范围**：snt9b23 涉及, snt9b 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog": "software",
  "description": "string",
  "finishTime": "string",
  "id": "event-001",
  "instanceId": "string",
  "instanceType": "devserver",
  "jobProgress": "string",
  "nodeName": "string",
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
