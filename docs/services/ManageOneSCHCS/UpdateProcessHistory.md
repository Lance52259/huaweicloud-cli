# UpdateProcessHistory

更新第三方审批结果

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/approval/v3.0/adapter/processhistory`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --audit_result
    required    string    body    最终审批结果, is_add为false时必填（通过pass，驳回reject，驳回并关闭 rejectedAndClosed）。
  --history.[N].comments
    required    string    body    审批意见。1~1024个字符。
  --history.[N].handle_time
    required    integer    body    处理时间（utc时间）的毫秒数
  --history.[N].handler_id
    required    string    body    审批步骤处理人ID。1~36个字符。
  --history.[N].handler_name
    required    string    body    处理人名称，1~256个字符。
  --history.[N].result
    required    string    body    审批结果（通过pass，驳回reject，驳回并关闭 rejectedAndClosed）。
  --is_add
    required    boolean    body    是否增量：true-增量更新，false-全量更新
  --task_id
    required    string    body    审批实例ID, 1~36个字符。
  --approval_histories.[N].arrive_time
    optional    string    body    审批到达时间。utc时间，格式为年月日时分秒。
  --approval_histories.[N].attachments.[N].attachment_id
    optional    string    body    附件ID
  --approval_histories.[N].attachments.[N].attachment_name
    optional    string    body    附件名称
  --approval_histories.[N].attachments.[N].delete_flag
    optional    boolean    body    附件清理标识。
  --approval_histories.[N].comments
    optional    string    body    审批意见。1~1024个字符。
  --approval_histories.[N].handle_time
    optional    string    body    审批处理时间。utc时间，格式为年月日时分秒。
  --approval_histories.[N].handler_id
    optional    string    body    当前审批人id。1~36个字符。
  --approval_histories.[N].handler_name
    optional    string    body    当前审批人名称。1~256个字符。
  --approval_histories.[N].id
    optional    string    body    审批历史的id。1~36个字符。
  --approval_histories.[N].process_id
    optional    string    body    审批流程id。1~64个字符。
  --approval_histories.[N].process_result
    optional    string    body    审批结果。1~36个字符。
  --approval_histories.[N].process_step_id
    optional    integer    body    当前审批步骤的序号。
  --approval_histories.[N].task_define_id
    optional    string    body    已经完成的任务的ID
  --approval_histories.[N].task_id
    optional    string    body    审批任务的id。1~36个字符。
  --approval_histories.[N].task_name
    optional    string    body    流程编排任务名称。
  --approval_task.applicant_id
    optional    string    body    审批申请人ID。1~36个字符。
  --approval_task.applicant_name
    optional    string    body    审批申请人名称。1~128个字符。
  --approval_task.approval_parameter_mode
    optional    string    body    包含审批输入参数
  --approval_task.attachment_params
    optional    string    body    附加参数
  --approval_task.create_time
    optional    integer    body    审批任务创建时间，utc时间，单位为毫秒数
  --approval_task.current_handler_id
    optional    string    body    当前审批步骤处理人ID。1~36个字符。
  --approval_task.current_handler_name
    optional    string    body    当前审批步骤处理人名称。1~128个字符。
  --approval_task.current_step_id
    optional    integer    body    当前审批步骤。数字表示。
  --approval_task.current_task_ids
    optional    string    body    流程引擎中的当前任务id,多个id之间用分号隔开
  --approval_task.id
    optional    string    body    审批任务的ID。1~36个字符。
  --approval_task.last_approv_time
    optional    integer    body    上次审批处理时间，utc时间，单位为毫秒数
  --approval_task.object_id
    optional    string    body    审批对象的ID。1~36个字符。
  --approval_task.object_type
    optional    string    body    审批对象的类型。1~64个字符。
  --approval_task.operate_type
    optional    string    body    操作类型
  --approval_task.process_engine_task_id
    optional    string    body    流程引擎中的id
  --approval_task.process_id
    optional    string    body    审批流程ID。1~64个字符。
  --approval_task.process_instance_id
    optional    string    body    审批流程实例ID。1~64个字符。
  --approval_task.process_type
    optional    string    body    流程类型
  --approval_task.region_id
    optional    string    body    region ID
  --approval_task.service_type
    optional    string    body    服务类型
  --approval_task.status
    optional    string    body    审批任务状态。1~32个字符。
  --approval_task.task_define_ids
    optional    string    body    模型中定义的任务的ID
  --history.[N].level
    optional    integer    body    审批层级，数字，0-100之间。
  --process_step_users.[N].approval_process_id
    optional    string    body    审批流程ID。1~36个字符。
  --process_step_users.[N].approval_user_id
    optional    string    body    审批节点的用户ID。1~36个字符。
  --process_step_users.[N].approval_user_name
    optional    string    body    审批节点的用户名称。1~36个字符。
  --process_step_users.[N].create_time
    optional    integer    body    审批流程创建时间，utc时间，单位为毫秒数
  --process_step_users.[N].id
    optional    string    body    审批节点的ID。1~36个字符。
  --process_step_users.[N].step_id
    optional    integer    body    审批节点编号。最多5级审批。1~5之间的整数。
  --process_step_users.[N].task_name
    optional    string    body    流程编排引擎对应的用户任务名称
  --process_step_users.[N].vdc_id
    optional    string    body    审批节点的用户对应的vdc的ID。
  --process_step_users.[N].vdc_name
    optional    string    body    审批节点的用户对应的vdc的名称。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateProcessHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateProcessHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_histories": [
      {
        "arrive_time": "value",
        "attachments": [
          {
            "attachment_id": "value",
            "attachment_name": "value",
            "delete_flag": true
          }
        ],
        "comments": "value",
        "handle_time": "value",
        "handler_id": "value",
        "handler_name": "value",
        "id": "value",
        "process_id": "value",
        "process_result": "value",
        "process_step_id": 1,
        "task_define_id": "value",
        "task_id": "value",
        "task_name": "value"
      }
    ],
    "approval_task": {
      "applicant_id": "value",
      "applicant_name": "value",
      "approval_parameter_mode": "value",
      "attachment_params": "value",
      "create_time": 1,
      "current_handler_id": "value",
      "current_handler_name": "value",
      "current_step_id": 1,
      "current_task_ids": "value",
      "id": "value",
      "last_approv_time": 1,
      "object_id": "value",
      "object_type": "value",
      "operate_type": "value",
      "process_engine_task_id": "value",
      "process_id": "value",
      "process_instance_id": "value",
      "process_type": "value",
      "region_id": "value",
      "service_type": "value",
      "status": "value",
      "task_define_ids": "value"
    },
    "audit_result": "value",
    "history": [
      {
        "comments": "value",
        "handle_time": 1,
        "handler_id": "value",
        "handler_name": "value",
        "level": 1,
        "result": "value"
      }
    ],
    "is_add": true,
    "process_step_users": [
      {
        "approval_process_id": "value",
        "approval_user_id": "value",
        "approval_user_name": "value",
        "create_time": 1,
        "id": "value",
        "step_id": 1,
        "task_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateProcessHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
