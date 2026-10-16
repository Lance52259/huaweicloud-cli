# ListInspectionJobs

查询巡检作业列表功能允许用户根据需求查询已创建的巡检作业列表。该功能适用于需要监控巡检作业状态、管理巡检任务或查看巡检结果的场景。使用此功能前，请确保您具备查询巡检作业的权限，并提供有效的项目ID。成功调用后，将返回符合条件的巡检作业列表，包括作业总数、当前页的作业数量以及每个作业的详细信息。若权限不足、项目ID无效或系统内部出现错误，将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/inspection-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_end_time
    optional    string    query    **参数解释**：创建结束时间。
    **约束限制**：可以与QueryCreateStartTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --create_start_time
    optional    string    query    **参数解释**：创建开始时间。
    **约束限制**：可以与QueryCreateEndTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --creator
    optional    string    query    **参数解释**：创建者。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,50]的字符串。
    **默认取值**：不涉及。
  --diagnosis_object
    optional    string    query    **参数解释**：诊断对象。
    **约束限制**：不涉及。
    **取值范围**：
      - TENANT_POOL：资源池
      - LITE_SERVER_SINGLE：轻量算力节点——单节点
      - LITE_SERVER_SUPER：轻量算力节点——超节点
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：作业ID，支持模糊查询。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为1到36位由数字、英文、下划线（_）或中划线（-）组成的字符，且开头和结尾不能有空格。
    **默认取值**：不涉及。
  --inspection_type
    optional    string    query    **参数解释**：巡检类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：10。
  --modelarts_offering_type
    optional    string    query    **参数解释**：ModelArts产品形态。
    **约束限制**：不涉及。
    **取值范围**：
      - LITE-CLUSTER：ModelArts Lite-Cluster
      - LITE-SERVER：ModelArts Lite-Server
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：巡检作业名称，支持模糊查询。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --result_status
    optional    string    query    **参数解释**：结果。
    **约束限制**：不涉及。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：作业状态。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - TERMINATING：终止中
      - TERMINATED：作业终止
    **默认取值**：不涉及。
  --update_end_time
    optional    string    query    **参数解释**：更新结束时间。
    **约束限制**：可以与QueryUpdateStartTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --update_start_time
    optional    string    query    **参数解释**：更新开始时间。
    **约束限制**：可以与QueryUpdateEndTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInspectionJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInspectionJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_end_time": "value",
    "create_start_time": "value",
    "creator": "value",
    "diagnosis_object": "value",
    "id": "value",
    "inspection_type": "value",
    "limit": 1,
    "modelarts_offering_type": "value",
    "name": "value",
    "offset": 1,
    "result_status": "value",
    "status": "value",
    "update_end_time": "value",
    "update_start_time": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListInspectionJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  inspection_jobs.[N].cost_time
    integer    **参数解释**：巡检耗时。
    **取值范围**：[0,100000]。
  inspection_jobs.[N].create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  inspection_jobs.[N].creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  inspection_jobs.[N].description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  inspection_jobs.[N].estimated_time
    integer    预估时间（分钟）
  inspection_jobs.[N].id
    string    **参数解释**：巡检作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  inspection_jobs.[N].item_configs.[N]
    array<object>    **参数解释**：巡检压测用例信息。
    **取值范围**：不涉及。
  inspection_jobs.[N].name
    string    **参数解释**：作业名称。
    **取值范围**：长度为[1,64]的数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  inspection_jobs.[N].result_status
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  inspection_jobs.[N].status
    string    **参数解释**：作业状态。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - TERMINATING：终止中
      - TERMINATED：作业终止
  inspection_jobs.[N].status_message
    string    **参数解释**：状态信息。
    **取值范围**：[0,500]。
  inspection_jobs.[N].types.[N]
    array<string>    **参数解释**：巡检类型。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
  inspection_jobs.[N].update_time
    string    **参数解释**：作业更新时间。
    **取值范围**：不涉及。
  inspection_jobs.[N].nodes_info.[N].node_ip
    string    **参数解释**：节点IP。
    **取值范围**：[0,50]。
  inspection_jobs.[N].nodes_info.[N].node_name
    string    **参数解释**：节点名称。
    **取值范围**：[0,50]。
  inspection_jobs.[N].nodes_info.[N].server_id
    string    **参数解释**：服务器ID。
    **取值范围**：[0,50]。
  inspection_jobs.[N].nodes_info.[N].node_id
    string    **参数解释**：节点id。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  inspection_jobs.[N].nodes_info.[N].vpc_id
    string    - **参数解释**：虚拟私有云id。
    - **约束限制**：不涉及。
    - **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    - **默认取值**：不涉及。
  inspection_jobs.[N].nodes_info.[N].flavor
    string    **参数解释**：规格。
    **取值范围**：[0,64]。
  inspection_jobs.[N].nodes_info.[N].super_node_name
    string    **参数解释**：超节点名称。
    **取值范围**：[0,255]。
  inspection_jobs.[N].nodes_info.[N].super_node_id
    string    **参数解释**：超节点ID。
    **取值范围**：[0,64]。
  inspection_jobs.[N].node_num
    integer    节点数量。
  inspection_jobs.[N].pool_id
    string    **参数解释**：作业对象，AI专属资源池/弹性集群ID。
    **约束限制**：offering取值为STANDARD，LITE-CLUSTER时生效。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  inspection_jobs.[N].pool_name
    string    **参数解释**：作业对象，AI专属资源池/弹性集群名称。
    **约束限制**：offering取值为STANDARD，LITE-CLUSTER时生效。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  inspection_jobs.[N].modelarts_offering_type
    string    **参数解释**：ModelArts产品形态。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：ModelArts Standard
      - LITE-CLUSTER：ModelArts Lite-Cluster
      - LITE-DEVSERVER：ModelArts Lite-Server（过时，由LITE-SERVER代替）
      - LITE-SERVER：ModelArts Lite-Server
    **默认取值**：不涉及。
  inspection_jobs.[N].diagnosis_object
    string    - **参数解释**：诊断对象。
    - **约束限制**：不涉及。
    - **取值范围**：
      - TRAIN_JOB：作业诊断，诊断指定的训练作业
      - TENANT_POOL：资源池诊断，包括物理资源池和逻辑资源池，nodes必填，诊断指定的节点
      - LITE_SERVER_SINGLE：轻量算力节点——单节点诊断，node_ids必填，诊断指定单节点
      - LITE_SERVER_SUPER：轻量算力节点——超节点诊断，node_ids必填，诊断指定超节点下的子节点
    - **默认取值**：不涉及。
  total
    integer    **参数解释**：巡检作业总数。
    **取值范围**：[0,1000]。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "inspection_jobs": [
    {
      "cost_time": 1000,
      "create_time": "2025-03-25T21:47:00Z",
      "creator": "creator-1",
      "description": "description of job",
      "diagnosis_object": "TENANT_POOL",
      "estimated_time": 10,
      "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
      "item_configs": [
        {
          "external_param": {
            "group_size": 2,
            "is_divide": true,
            "stress_count": 10,
            "stress_time": 3600
          },
          "inspection_type": "STANDARD",
          "interval_time": 1000,
          "item_category": "HOST_CONFIG_STATUS",
          "item_type": "DEEP_AI_CORE",
          "times": 1
        }
      ],
      "modelarts_offering_type": "STANDARD",
      "name": "InspectionJob-1",
      "node_num": 0,
      "nodes_info": "string",
      "pool_id": "pool-1",
      "pool_name": "pool-1",
      "result_status": "NORMAL",
      "status": "CREATING",
      "status_message": "预计xx分钟执行完成",
      "types": [
        "STANDARD"
      ],
      "update_time": "2025-03-25T21:47:00Z"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
