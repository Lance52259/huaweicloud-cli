# ListJobs

查询任务列表接口用于获取当前用户下的任务列表。该接口适用于以下场景：当需要查看任务状态、管理任务进度或统计任务数量时，用户可通过此接口获取当前用户下所有任务的详细信息。使用该接口的前提条件是用户已登录系统且具有查看任务的权限。调用接口成功后，系统将返回当前用户下的任务列表，包括任务ID、名称、状态、创建时间等信息。若用户未登录、无权限访问或系统中未配置任务，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：单页查询最大数量，该值为空时默认返回100条记录，单页最大允许查询500条记录。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：关联的资源名称，与resource配合使用。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页查询的偏移量，查询第一页时为空。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --resource
    optional    string    query    **参数解释**：任务关联的资源类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - pools：资源池
    **默认取值**：不涉及。
  --since
    optional    integer    query    **参数解释**：查询起始时间，单位毫秒。默认从30天前开始查询。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：任务类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - replace-node：故障节点替换任务。
    - reboot-node：节点重启任务。
    - reset-nodes：节点重置任务。
    **默认取值**：不涉及。
  --until
    optional    integer    query    **参数解释**：查询终止时间，单位毫秒。默认当前时间。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "resource": "value",
    "since": 1,
    "type": "value",
    "until": 1
  }
}
```

```bash
hcloud ModelArts ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**： 结果总数。
    **取值范围**： 不涉及。
  items.[N].startTimestamp
    integer    **参数解释**： job开始处理时间，单位毫秒。
    **取值范围**： 不涉及。
  items.[N].endTimestamp
    integer    **参数解释**： Job结束时间，单位毫秒。
    **取值范围**： 不涉及。
  items.[N].jobId
    string    **参数解释**： 任务ID。
    **取值范围**： 不涉及。
  items.[N].jobName
    string    **参数解释**： 任务名称。
    **取值范围**： 不涉及。
  items.[N].involvedObjects
    string    **参数解释**： Job关联的资源，比如资源池描述。
    **取值范围**： 不涉及。
  items.[N].inputs
    string    **参数解释**： Job输入参数。
    **取值范围**： 不涉及。
  items.[N].phase
    string    **参数解释**： Job状态。
    **取值范围**： 可选值如下：
    - Running：任务正在运行中。
    - Success：任务执行成功。
    - Failed：任务执行失败。
  items.[N].suspend
    boolean    **参数解释**： Job是否被挂起。
    **取值范围**： 不涉及。
  items.[N].type
    string    **参数解释**： Job类型。
    **取值范围**： 不涉及。
  items.[N].conditions
    string    **参数解释**： Job的执行过程信息。
    **取值范围**： 不涉及。
  items.[N].message
    string    **参数解释**： Job执行失败时返回执行信息。
    **取值范围**： 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 22,
  "items": [
    {
      "conditions": "[{\"type\":\"Complete\",\"status\":\"True\",\"lastTransitionTime\":\"2025-09-15T11:31:31Z\",\"reason\":\"Success\",\"message\":\"reboot progress: total: 1, completed: 1, rebooting: 0, failed: 0\"}]",
      "endTimestamp": 1757935891000,
      "inputs": "[{\"name\":\"PoolName\",\"value\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\"},{\"name\":\"NodeName\",\"value\":\"os-node-created-4n6s7\"}]",
      "involvedObjects": "[{\"kind\":\"Pool\",\"name\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\",\"uid\":\"df88e877-08fa-44ab-9f0c-2926c4814ea2\",\"apiVersion\":\"os.modelarts.huaweicloud/v1\",\"resourceVersion\":\"1804287231\"}]",
      "jobId": "8777d6bc-fee5-4c47-b46d-884189898ecb",
      "jobName": "reboot-node-pool-b15e-6f5da086876d4cd084d36f8bd3346036-tbl97",
      "phase": "Success",
      "startTimestamp": 1757935854000,
      "type": "reboot-node"
    },
    {
      "conditions": "[{\"type\":\"Complete\",\"status\":\"False\",\"lastTransitionTime\":\"2025-09-15T11:13:22Z\",\"reason\":\"Failed\",\"message\":\"reboot progress: total: 1, completed: 0, rebooting: 0, failed: 1, failedNodes[os-node-created-62g8b: duration must between 900 seconds(15 minutes) and 43200 seconds(12 hours)]\"}]",
      "endTimestamp": 1757934803000,
      "inputs": "[{\"name\":\"PoolName\",\"value\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\"},{\"name\":\"NodeName\",\"value\":\"os-node-created-62g8b\"}]",
      "involvedObjects": "[{\"kind\":\"Pool\",\"name\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\",\"uid\":\"df88e877-08fa-44ab-9f0c-2926c4814ea2\",\"apiVersion\":\"os.modelarts.huaweicloud/v1\",\"resourceVersion\":\"1804282251\"}]",
      "jobId": "52cf3c70-4e3a-4a28-8e03-3ce075482a0c",
      "jobName": "reboot-node-pool-b15e-6f5da086876d4cd084d36f8bd3346036-mn4vh",
      "message": "os-node-created-62g8b: duration must between 900 seconds(15 minutes) and 43200 seconds(12 hours)",
      "phase": "Failed",
      "startTimestamp": 1757934802000,
      "type": "reboot-node"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
