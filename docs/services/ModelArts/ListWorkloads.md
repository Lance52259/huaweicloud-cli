# ListWorkloads

查询专属资源池作业列表接口用于获取指定专属资源池中的作业信息列表。该接口适用于以下场景：当需要监控专属资源池的资源使用情况、查看作业状态或管理资源分配时，用户可通过此接口获取专属资源池中作业的详细信息。使用该接口的前提条件是专属资源池已存在且用户具有相应的权限（如管理员权限或资源管理权限）。调用接口成功后，系统将返回专属资源池中作业的列表，包括作业ID、名称、状态、资源使用情况等详细信息。若专属资源池不存在、用户无权限操作或资源池当前不可用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/workloads`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池的ID，取值自资源池详情的metadata.name字段。
    **约束限制**：不涉及。
    **取值范围**：只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **默认取值**：不涉及。
  --ascend
    optional    boolean    query    **参数解释**：指定查询资源池作业列表是否按照升序排序。
    **约束限制**：需要配合sort查询参数使用。
    **取值范围**：可选值如下：
    - true：按照升序排序。
    - false：按照降序排序。
    **默认取值**：false。
  --hostip
    optional    array<string>    query    **参数解释**：节点IP地址，用于过滤在该节点上运行的workload。支持多个IP，传递多个参数或用逗号分隔.
    **约束限制**：指定此参数时，不支持分页（limit/offset会被忽略）。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页单次查询返回的资源数量。
    **约束限制**：不涉及。
    **取值范围**：0 - 500。
    **默认取值**：500。
  --offset
    optional    string    query    **参数解释**：分页查询的偏移量。
    **约束限制**：不涉及。
    **取值范围**：0-2147483647。
    **默认取值**：0。
  --sort
    optional    string    query    **参数解释**：查询资源池作业列表的排序条件。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - create_time：根据作业创建时间排序。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：根据作业状态查询资源池作业列表。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Queue：排队中的作业。
    - Pending：等待中的作业。
    - Abnormal：异常的作业。
    - Terminating：中止中的作业。
    - Creating：创建中的作业。
    - Running：运行中的作业。
    - Completed：已完成的作业。
    - Terminated：已终止的作业。
    - Failed：运行失败的作业。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：根据作业类型查询资源池作业列表。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - train：训练作业
    - infer：推理服务
    - notebook：Notebook作业
    - x-infer：新版推理作业
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListWorkloads --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListWorkloads --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "ascend": true,
    "hostip": [
      "value1"
    ],
    "limit": 1,
    "offset": "value",
    "sort": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud ModelArts ListWorkloads --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v1：当前资源版本为v1
  kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - WorkloadList：作业列表
  items.[N].apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v1：当前资源版本为v1
  items.[N].kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - Workload：资源池作业
  items.[N].type
    string    **参数解释**：资源池中作业的业务类型。
    **取值范围**：可选值如下：
    - train：训练作业
    - infer：推理服务
    - notebook：Notebook作业
    - x-infer：新版推理作业
  items.[N].namespace
    string    **参数解释**：集群中作业所属的命名空间。
    **取值范围**：不涉及。
  items.[N].name
    string    **参数解释**：作业的名称。
    **取值范围**：不涉及。
  items.[N].jobName
    string    **参数解释**：作业的归属的上层业务的名称。
    **取值范围**：不涉及。
  items.[N].uid
    string    **参数解释**：作业的ID。
    **取值范围**：不涉及。
  items.[N].jobUUID
    string    **参数解释**：作业的归属的上层业务的ID。
    **取值范围**：不涉及。
  items.[N].flavor
    string    **参数解释**：作业的资源规格。
    **取值范围**：不涉及。
  items.[N].status
    string    **参数解释**：作业状态。
    **取值范围**：不涉及。
  items.[N].userName
    string    **参数解释**：作业创建者。
    **取值范围**：不涉及。
  items.[N].resourceRequirement.cpu
    string    **参数解释**：作业的运行使用的CPU资源量。
    **取值范围**：不涉及。
  items.[N].resourceRequirement.memory
    string    **参数解释**：作业的运行使用的内存资源量。
    **取值范围**：不涉及。
  items.[N].resourceRequirement.nvidia.com/gpu
    string    **参数解释**：作业的运行使用的GPU资源量。
    **取值范围**：不涉及。
  items.[N].resourceRequirement.huawei.com/ascend-310
    string    **参数解释**：作业的运行使用的snt3类型NPU资源量。
    **取值范围**：不涉及
  items.[N].resourceRequirement.huawei.com/ascend-1980
    string    **参数解释**：作业的运行使用的snt9类型NPU资源量。
    **取值范围**：不涉及。
  items.[N].priority
    string    **参数解释**：作业的优先级。
    **取值范围**：不涉及。
  items.[N].runningDuration
    integer    **参数解释**：作业的运行时长，以秒为单位。
    **取值范围**：不涉及。
  items.[N].pendingDuration
    integer    **参数解释**：作业的排队时长，以秒为单位。
    **取值范围**：不涉及。
  items.[N].pendingPosition
    integer    **参数解释**：作业当前的排队位置。
    **取值范围**：不涉及。
  items.[N].createTime
    integer    **参数解释**：作业的Unix创建时间戳，以毫秒为单位。
    **取值范围**：不涉及。
  items.[N].gvk
    string    **参数解释**：作业的k8s资源类型、分组和版本。
    **取值范围**：不涉及。
  items.[N].hostIps
    string    **参数解释**：作业运行的节点IP列表，以“,”分隔。
    **取值范围**：不涉及。
  items.[N].nodes.[N].hostIp
    string    **参数解释**：作业运行节点的IP地址。
    **取值范围**：不涉及。
  items.[N].nodes.[N].npuTopologyPlacement
    string    **参数解释**：NPU卡的资源使用拓扑信息，长度为16的二进制编码，右起第一位编码代表卡1。其中，1表示占用，0表示空闲。例如，16卡的机型中卡1和卡15被占用，值为0100000000000001；8卡的机型中卡1和卡7被占用，返回值为0000000001000001。
    **取值范围**：不涉及。
  items.[N].nodes.[N].resourceRequirement.cpu
    string    **参数解释**：作业的运行使用的CPU资源量。
    **取值范围**：不涉及。
  items.[N].nodes.[N].resourceRequirement.memory
    string    **参数解释**：作业的运行使用的内存资源量。
    **取值范围**：不涉及。
  items.[N].nodes.[N].resourceRequirement.nvidia.com/gpu
    string    **参数解释**：作业的运行使用的GPU资源量。
    **取值范围**：不涉及。
  items.[N].nodes.[N].resourceRequirement.huawei.com/ascend-310
    string    **参数解释**：作业的运行使用的snt3类型NPU资源量。
    **取值范围**：不涉及。
  items.[N].nodes.[N].resourceRequirement.huawei.com/ascend-1980
    string    **参数解释**：作业的运行使用的snt9类型NPU资源量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "createTime": 1733152598000,
      "gvk": "batch.volcano.sh/v1alpha1, Kind=Job",
      "hostIps": "192.168.81.93,192.168.73.217",
      "jobName": "DI-job-202412022313-hlyh5",
      "jobUUID": "19d05662-0f87-43c7-8426-1ccf4b30179b",
      "kind": "Workload",
      "name": "ma-job-19d05662-0f87-43c7-8426-1ccf4b30179b",
      "namespace": "os-pool-train-dSnt9b-memarts1-1ccf4b30179b",
      "nodes": [
        {
          "hostIp": "192.168.81.93",
          "npuTopologyPlacement": "0x00ff",
          "resourceRequirement": {
            "cpu": "180 Cores",
            "huawei.com/ascend-1980": "8",
            "memory": "1.18 TiB"
          }
        },
        {
          "hostIp": "192.168.73.217",
          "npuTopologyPlacement": "0x00ff",
          "resourceRequirement": {
            "cpu": "180 Cores",
            "huawei.com/ascend-1980": "8",
            "memory": "1.18 TiB"
          }
        }
      ],
      "pendingPosition": -1,
      "priority": "1",
      "resourceRequirement": {
        "cpu": "360 Cores",
        "memory": "2.36 TiB"
      },
      "runningDuration": 1857065,
      "status": "Running",
      "type": "train",
      "uid": "837ad51b-7c39-41f7-82e9-ea904cbb8ed6"
    }
  ],
  "kind": "WorkloadList"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
