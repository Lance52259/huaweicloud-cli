# ListScheduledEvents

查询计划事件列表信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scheduled-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    array<string>    query    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 支持批量筛选，批量筛选时传递多个参数，且最多支持100个。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：100。
  --nodeName
    optional    string    query    **参数解释**：节点名称，取值自节点详情的metadata.name字段。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量,表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --poolName
    optional    string    query    **参数解释**：资源池名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。查询指定standard cluster和lite cluster下节点的计划事件时可传递该参数。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --publishEndTime
    optional    string    query    **参数解释**：事件发布结束时间,按照时间范围过滤。
    **约束限制**：按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --publishStartTime
    optional    string    query    **参数解释**：事件发布开始时间,按照时间范围过滤。
    **约束限制**：按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --state
    optional    array<string>    query    **参数解释**：事件状态。
    **约束限制**：不涉及。
    **取值范围**：可选择值如下：
    - inquiring: 待授权
    - scheduled: 待执行
    - executing: 执行中
    - completed: 执行成功
    - failed: 执行失败
    - canceled: 取消
    **默认取值**：不涉及。
  --type
    optional    array<string>    query    **参数解释**：事件类型。
    **约束限制**：不涉及。
    **取值范围**：可选择值如下：
    - system-maintenance：系统维护
    - localdisk-recovery：本地盘恢复
    - node_reboot：节点重启
    - operation-request：运维授权
    - node_maintenance：超节点维护
    - node_redeploy：超节点重部署
    - node_localdisk_recovery 超节点本地盘恢复
    **默认取值**：不涉及。
  --workspaceId
    optional    string    query    **参数解释**：工作空间ID，默认值为0，取值于查询workspaces列表的接口的id字段。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长小于63个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListScheduledEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListScheduledEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "limit": 1,
    "nodeName": "value",
    "offset": 1,
    "poolName": "value",
    "publishEndTime": "value",
    "publishStartTime": "value",
    "state": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "workspaceId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListScheduledEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].id
    string    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **取值范围**：不涉及。
  events.[N].catalog
    string    **参数解释**：事件分类。
    **取值范围**：不涉及。
  events.[N].isHyperNode
    string    **参数解释**：超节点标识。
    **约束限制**：不涉及。
    **取值范围**：true / false
    **默认取值**：false
  events.[N].type
    string    **参数解释**：事件类型。
    **取值范围**：可选值如下：
    - system-maintenance：系统维护
    - localdisk-recovery：本地盘恢复
    - node_reboot：节点重启
    - operation-request：运维授权
    - node_maintenance：超节点维护
    - node_redeploy：超节点重部署
    - node_localdisk_recovery 超节点本地盘恢复
  events.[N].description
    string    **参数解释**：对计划事件的描述信息。系统自动生成。
    **取值范围**：不涉及。
  events.[N].state
    string    **参数解释**：事件状态。
    **取值范围**：可选择值如下：
    - inquiring: 待授权
    - scheduled: 待执行
    - executing: 执行中
    - completed: 执行成功
    - failed: 执行失败
    - canceled: 取消
    - part-completed: 部分成功
  events.[N].publishTime
    string    **参数解释**：事件发布时间。
    **取值范围**：不涉及。
  events.[N].startTime
    string    **参数解释**：事件开始时间。
    **取值范围**：不涉及。
  events.[N].finishTime
    string    **参数解释**：事件完成时间。
    **取值范围**：不涉及。
  events.[N].notBefore
    string    **参数解释**：事件计划执行开始时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
  events.[N].probeMsg
    string    **参数解释**：提示信息。
    **取值范围**：不涉及。
  events.[N].executeOptions.serialNumber
    string    **参数解释**：序列号。
  events.[N].redeployType.[N]
    array<string>    **参数解释**：节点重部署类型列表，标识该计划事件支持的重部署方式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - SOFT：表示支持重部署
    - HARD：表示支持强制重部署
    **默认取值**：不涉及。
  events.[N].autoRecoveryCheckTime
    string    **参数解释**：事件系统自动授权执行时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
  events.[N].nodes.[N].eventId
    string    **参数解释**：Iaas计划事件Id。
    **取值范围**：不涉及。
  events.[N].nodes.[N].isFaultNode
    boolean    **参数解释**：是否故障节点。
    **取值范围**：不涉及。
  events.[N].nodes.[N].nodeName
    string    **参数解释**：节点名称。
    **取值范围**：不涉及。
  events.[N].nodes.[N].instanceId
    string    **参数解释**：节点ID。
    **取值范围**：不涉及。
  events.[N].nodes.[N].instanceType
    string    **参数解释**：实例类型。
    **取值范围**：不涉及。
  events.[N].nodes.[N].underLyingInstanceId
    string    **参数解释**：底层实例Id。
    **取值范围**：不涉及。
  events.[N].nodes.[N].flavorSupportRedeploy
    boolean    **参数解释**：节点规格是否支持重部署。
    **取值范围**：不涉及。
  events.[N].nodes.[N].poolName
    string    **参数解释**：资源池名称。
    **取值范围**：不涉及。
  events.[N].nodes.[N].poolDisplayName
    string    **参数解释**：资源池显示名称。
    **取值范围**：不涉及。
  events.[N].nodes.[N].state
    string    **参数解释**：Iaas计划事件状态。
    **取值范围**：不涉及。
  events.[N].nodes.[N].publishTime
    string    **参数解释**：Iaas事件发布时间。
    **取值范围**：不涉及。
  events.[N].nodes.[N].startTime
    string    **参数解释**：Iaas事件开始时间。
    **取值范围**：不涉及。
  events.[N].nodes.[N].finishTime
    string    **参数解释**：Iaas事件完成时间。
    **取值范围**：不涉及。
  events.[N].nodes.[N].jobProgress
    string    **参数解释**：重部署进度。
    **取值范围**：不涉及。
  events.[N].instanceId
    string    **参数解释**：节点ID。计算服务系统自动生成的实例ID，长度小于63。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].InstanceId。
  events.[N].nodeName
    string    **参数解释**：节点名称，取值自节点详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].nodeName。
  events.[N].instanceType
    string    **参数解释**：节点类型归属。
    **取值范围**可选择值如下：
    - devserver：lite-server节点 
    - lite-cluster lite池 
    - standard 标准池
    **约束限制**：待废弃: 请使用 nodes[0].instanceType。
  events.[N].underLyingInstanceId
    string    **参数解释**：超节点场景对应ECS服务器ID。计算服务系统自动生成的实例ID，长度小于63。 
    **取值范围**：超节点涉及, snt9b 不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].underLyingInstanceId。
  events.[N].flavorSupportRedeploy
    boolean    **参数解释**：规格是否支持重部署。
    **取值范围**：true/false。
    **约束限制**：待废弃: 请使用 nodes[0].flavorSupportRedeploy。
  events.[N].poolName
    string    **参数解释**：资源池名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].poolName。
  events.[N].poolDisplayName
    string    **参数解释**：资源池对外显示的名称, lite-cluster、standard才具有，取值自资源池详情的metadata.labels字段。只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **取值范围**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].poolDisplayName。
  events.[N].jobProgress
    string    **参数解释**：重部署执行的实时进度信息，系统自动生成。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
    **约束限制**：待废弃: 请使用 nodes[0].jobProgress。
  count
    integer    **参数解释**：计划事件总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "events": [
    {
      "catalog": "system-maintenance",
      "description": "",
      "flavorSupportRedeploy": true,
      "id": "ma-event-e2df806e",
      "instanceId": "instance-8e4c3d2e9f7a5b6c1d0e4f5a6b7c8d9e",
      "instanceType": "standard",
      "isHyperNode": true,
      "nodeName": "node-7a3b2c1d",
      "nodes": [
        {
          "eventId": "event-001",
          "flavorSupportRedeploy": true,
          "instanceId": "instance-8e4c3d2e9f7a5b6c1d0e4f5a6b7c8d9e",
          "instanceType": "standard",
          "isFaultNode": true,
          "nodeName": "node-7a3b2c1d",
          "poolDisplayName": "pool-2c1d3e4f5a6b7c8d9e0f1a2b3c4d5e6",
          "poolName": "pool-2c1d3e4f5a6b7c8d",
          "publishTime": "2026-08-05T10:23:25Z",
          "state": "canceled",
          "underLyingInstanceId": "underlyinginstance-25f392f0b3e6"
        }
      ],
      "poolDisplayName": "pool-2c1d3e4f5a6b7c8d9e0f1a2b3c4d5e6",
      "poolName": "pool-2c1d3e4f5a6b7c8d",
      "probeMsg": "",
      "publishTime": "2026-08-05T10:23:25Z",
      "state": "canceled",
      "type": "system-maintenance",
      "underLyingInstanceId": "underlyinginstance-25f392f0b3e6"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
