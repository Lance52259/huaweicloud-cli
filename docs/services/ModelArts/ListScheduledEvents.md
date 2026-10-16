# ListScheduledEvents

查询计划事件列表信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scheduled-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。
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
    - inquiring: 待授权,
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

1. 执行 `hcloud ModelArts ListScheduledEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListScheduledEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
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

```bash
hcloud ModelArts ListScheduledEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].id
    string    **参数解释**：计划事件ID，取值查询计划事件列表接口的event_id字段。 系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63。
    **取值范围**：不涉及。
  events.[N].catalog
    string    **参数解释**：事件分类。
    **取值范围**：可选值如下： - hardware：硬件维修。 - software：软件维修。
  events.[N].type
    string    **参数解释**：事件类型。
    **取值范围**：可选值如下：
    - system-maintenance：系统维护
    - localdisk-recovery：本地盘恢复
    - node_reboot：节点重启
    - operation-request：运维授权
    - node_maintenance：超节点维护
    - node_redeploy：超节点重部署
    - node_localdisk_recovery 超节点本地盘恢复。
  events.[N].description
    string    **参数解释**：对计划事件的描述信息。系统自动生成。
    **取值范围**：不涉及。
  events.[N].state
    string    **参数解释**：事件状态。
    **取值范围**：可选择值如下：
    - inquiring: 待授权,
    - scheduled: 待执行,
    - executing: 执行中,
    - completed: 执行成功
    - failed: 执行失败
    - canceled: 取消
  events.[N].instanceType
    string    **参数解释**：节点类型归属。
    **取值范围**可选择值如下：
    - devserver：lite-server节点
    - lite-cluster lite池
    - standard 标准池
  events.[N].instanceId
    string    **参数解释**：服务器ID。计算服务系统自动生成的实例ID，长度小于63。
    **取值范围**：不涉及。
  events.[N].nodeName
    string    **参数解释**：节点名称，取值自节点详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
  events.[N].poolName
    string    **参数解释**：资源池名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，小于63个字符。
    **取值范围**：不涉及。
  events.[N].poolDisplayName
    string    **参数解释**：资源池对外显示的名称, lite-cluster、standard才具有，取值自资源池详情的metadata.name字段。只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **取值范围**：不涉及。
  events.[N].publishTime
    string    **参数解释**：事件发布时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  events.[N].startTime
    string    **参数解释**：事件开始时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  events.[N].finishTime
    string    **参数解释**：事件完成时间。
    **约束限制**：格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  events.[N].notBefore
    string    **参数解释**：事件计划执行开始时间，格式为UTC时间字符串：2025-09-15T07:02:30Z。
    **约束限制**：大于当前时间。
    **取值范围**：不涉及。
    **默认取值**：不填表示立即执行。
  events.[N].probeMsg
    string    **参数解释**：提示信息。
    **约束限制**：系统自动生成，只能以小写字母开头，数字、中划线组成，不能以中划线结尾，长度小于63字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  events.[N].jobProgress
    string    **参数解释**：计划事件执行的实时进度信息，系统自动生成。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  events.[N].redeployType.[N]
    array<string>    **参数解释**：节点的重部署类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：- HARD：表示支持强制重部署, - SOFT：表示支持重部署
    **默认取值**：不涉及。
  events.[N].underLyingInstanceId
    string    **参数解释**：snt9b23 场景对应ECS服务器ID。计算服务系统自动生成的实例ID，长度小于63。 
    **取值范围**：snt9b23 涉及, snt9b 不涉及。
  count
    integer    **参数解释**：计划事件总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "events": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
