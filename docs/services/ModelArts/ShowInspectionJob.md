# ShowInspectionJob

查询巡检作业详情接口用于获取指定巡检任务的详细信息，包括任务状态、配置参数、执行结果等。该接口适用于以下场景：用户需要监控巡检任务的执行情况、查看任务结果或分析任务状态。使用该接口的前提条件是巡检作业已存在且用户具有管理员权限。调用该接口后，用户将获得巡检作业的详细信息，便于进一步分析或处理。若巡检作业不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/inspection-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowInspectionJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  complete_time
    string    **参数解释**：巡检完成时间。
    **取值范围**：[0,50]。
  cost_time
    integer    **参数解释**：巡检耗时。
    **取值范围**：[0,100000]。
  create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  estimated_time
    integer    预估时间（分钟）
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  item_configs.[N]
    array<object>    **参数解释**：巡检压测用例信息。
    **取值范围**：不涉及。
  job_status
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
  name
    string    **参数解释**：作业名称。
    **取值范围**：长度为[1,64]的数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  nodes_info.[N].node_ip
    string    **参数解释**：节点IP。
    **取值范围**：[0,50]。
  nodes_info.[N].node_name
    string    **参数解释**：节点名称。
    **取值范围**：[0,50]。
  nodes_info.[N].server_id
    string    **参数解释**：服务器ID。
    **取值范围**：[0,50]。
  nodes_info.[N].node_id
    string    **参数解释**：节点id。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  nodes_info.[N].vpc_id
    string    - **参数解释**：虚拟私有云id。
    - **约束限制**：不涉及。
    - **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    - **默认取值**：不涉及。
  nodes_info.[N].flavor
    string    **参数解释**：规格。
    **取值范围**：[0,64]。
  nodes_info.[N].super_node_name
    string    **参数解释**：超节点名称。
    **取值范围**：[0,255]。
  nodes_info.[N].super_node_id
    string    **参数解释**：超节点ID。
    **取值范围**：[0,64]。
  pool_id
    string    **参数解释**：AI专属资源池/弹性集群ID。
    **取值范围**：长度为[4,255]的数字、英文、下划线（_）或中划线（-）组成的字符。
  pool_name
    string    **参数解释**：AI专属资源池/弹性集群名称。
    **取值范围**：长度为[4,255]的数字、英文、下划线（_）或中划线（-）组成的字符。
  result_status
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  status_message
    string    **参数解释**：状态信息，如运行中的预计允许时长、运行失败的失败信息。
    **取值范围**：[0,500]。
  types.[N]
    array<string>    **参数解释**：巡检类型。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
  update_time
    string    **参数解释**：作业更新时间。
    **取值范围**：不涉及。
  modelarts_offering_type
    string    **参数解释**：ModelArts产品形态。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：ModelArts Standard
      - LITE-CLUSTER：ModelArts Lite-Cluster
      - LITE-DEVSERVER：ModelArts Lite-Server（过时，由LITE-SERVER代替）
      - LITE-SERVER：ModelArts Lite-Server
    **默认取值**：不涉及。
  diagnosis_object
    string    - **参数解释**：诊断对象。
    - **约束限制**：不涉及。
    - **取值范围**：
      - TRAIN_JOB：作业诊断，诊断指定的训练作业
      - TENANT_POOL：资源池诊断，包括物理资源池和逻辑资源池，nodes必填，诊断指定的节点
      - LITE_SERVER_SINGLE：轻量算力节点——单节点诊断，node_ids必填，诊断指定单节点
      - LITE_SERVER_SUPER：轻量算力节点——超节点诊断，node_ids必填，诊断指定超节点下的子节点
    - **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "complete_time": "2025-03-05T12:12:12.000Z",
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
  "job_status": "CREATING",
  "modelarts_offering_type": "STANDARD",
  "name": "InspectionJob-1",
  "nodes_info": [
    {
      "flavor": "string",
      "node_id": "f8ab3ae2",
      "node_ip": "170.156.100.123",
      "node_name": "node-1",
      "server_id": "od-node-1",
      "super_node_id": "super-node-id",
      "super_node_name": "super-node-name",
      "vpc_id": "vpc-id"
    }
  ],
  "pool_id": "pool-id",
  "pool_name": "pool-1",
  "result_status": "NORMAL",
  "status_message": "预计xx分钟执行完成",
  "types": [
    "STANDARD"
  ],
  "update_time": "2025-03-25T21:47:00Z"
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
