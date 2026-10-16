# ListWorkflowExecutions

该接口可获取执行任务的执行历史。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cms/workflow/{{workflow_id}}/executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    任务id，从工作流命令列表中获取的工作流id。
  --x_enterprise_project_id
    optional    string    query    所属的企业项目id。
```

## 请求示例

```bash
hcloud AOM ListWorkflowExecutions/v1 --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].workflow_id
    string    流程定义ID
  [N].execution_id
    string    流程执行实例ID
  [N].status
    string    流程实例执行状态
  [N].begin_time
    integer    流程实例创建时间，格式：UTC时间戳
  [N].end_time
    integer    流程实例结束时间，格式：UTC时间戳
  [N].last_update_time
    integer    流程实例上次更新时间，格式：UTC时间戳
  [N].created_by
    string    流程实例创建者
  [N].approve_user_name_list.[N]
    array<string>    审批人列表
  [N].execution_result_list.[N].node_id
    string    流程节点ID。
  [N].execution_result_list.[N].begin_time
    integer    节点开始执行时间。
  [N].execution_result_list.[N].end_time
    integer    节点执行结束时间。
  [N].execution_result_list.[N].function_execution_id
    string    FunctionGraph的执行id。
  [N].execution_result_list.[N].output
    object    节点输出。
  [N].execution_result_list.[N].status
    string    节点状态。
  [N].project_id
    string    租户从IAM申请到的projectid，一般为32位字符串。
  [N].workflow_edit_time
    integer    执行工作流的修改时间，格式：UTC时间戳
  [N].last_record_id_with_snapshot
    string    执行快照
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "approve_user_name_list": [],
    "begin_time": 1600000000,
    "create_by": "xxx",
    "end_time": 1600000000,
    "execution_id": "xxxx",
    "execution_result_list": [
      {
        "begin_time": 16000000,
        "end_time": 160000000,
        "function_execution_id": "xxxxx",
        "node_id": "delete-workload-pod",
        "output": {
          "fail": [],
          "in_execution": [],
          "not_performed": [],
          "success": [
            {
              "app": "xxxxxx",
              "availableReplicas": 0,
              "cceWorkloadCluster": "xxxxxx",
              "cceWorkloadType": "deployments",
              "cmdb_work_load_id": "xxxxxxx",
              "code": "0",
              "creationTimestamp": " ",
              "current_project": true,
              "execute_time": "35505",
              "id": "xxxxx",
              "log": "Restart Success.",
              "matchLabels": "{\"app\":\"xxxxx\",\"version\":\"xxxx\"}",
              "name": "xxxxxx",
              "namespace": "default",
              "replicas": 1,
              "type": "manual"
            }
          ]
        },
        "status": "success"
      }
    ],
    "project_id": "xxxxxxx",
    "status": "success",
    "workflowEditTime": 0,
    "workflow_id": "xxxxxxx"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009004",
  "error_message": "auth failed.",
  "http_code": "401"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001405",
  "error_msg": "execution internal server error.",
  "http_code": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
