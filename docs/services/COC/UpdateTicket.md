# UpdateTicket

变更单状态修改，请求路径中的ticket_type为固定值change，且ticket_id传递变更单单号。此接口可操作变更开始、变更结束、变更取消和添加变更结果操作。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{ticket_type}}/tickets/{{ticket_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ticket_id
    required    string    path    变更单工单单号。
  --ticket_type
    required    string    path    需要修改的工单类型，此处需传递固定值change，表示更新变更单状态。
  --history_info.action
    optional    string    body    -| 操作类型。 · change_start_change_success：变更开始 · change_end_change_success：变更结束 · change_set_change_result_success：变更成功添加变更结果 · change_result_failed：变更失败添加变更结果 · change_cancel_change_success：变更取消
  --sub_tickets.[N].change_fail_type
    optional    string    body    变更失败类型。
  --sub_tickets.[N].change_result
    optional    string    body    变更结果。
  --sub_tickets.[N].comment
    optional    string    body    变更失败原因描述。
  --sub_tickets.[N].is_monitor_found
    optional    boolean    body    是否被监控发现。
  --sub_tickets.[N].is_rollback_success
    optional    boolean    body    是否回退成功。
  --sub_tickets.[N].is_verified_in_change_time
    optional    boolean    body    在时间窗内是否可验证。
  --sub_tickets.[N].rollback_end_time
    optional    integer    body    回退结束时间。
  --sub_tickets.[N].rollback_start_time
    optional    integer    body    回退开始时间。
  --sub_tickets.[N].ticket_id
    optional    string    body    子单ID。
  --sub_tickets.[N].verified_docs
    optional    string    body    验证文档ID。
  --ticket_info.phase
    optional    string    body    -| 工单操作的类型，枚举值。 · phase_change_end：完成 · phase_change_cancel：撤销 · phase_change_draft：草稿 · phase_change_implemente：变更实施和验证 · phase_change_apply：申请人确认 · phase_change_approve：审批中 · phase_change_close：关闭
  --ticket_info.work_flow_status
    optional    string    body    工单状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateTicket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateTicket --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "history_info": {
      "action": "change_set_change_result_success"
    },
    "sub_tickets": [
      {
        "change_fail_type": "fr_dependent_service_issue",
        "change_result": "change_result_failed",
        "comment": "备注信息",
        "is_monitor_found": true,
        "is_rollback_success": true,
        "is_verified_in_change_time": true,
        "rollback_end_time": 1677674295413,
        "rollback_start_time": 1677674295413,
        "ticket_id": "b74acf6b-215c-4f4f-bff0-ad8bef57c8ad",
        "verified_docs": "170b5-8756-489a-9f23-12e7"
      }
    ],
    "ticket_info": {
      "phase": "phase_change_end",
      "work_flow_status": "COMPLETE"
    }
  },
  "path": {
    "ticket_id": "value",
    "ticket_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.is_start_process_async
    boolean    是否异步启动流程，该值固定值true，表示后台创建工单为异步流程。
  data.is_update_null
    boolean    是否重新提交空字段。
  data.is_return_full_info
    boolean    是否返回全部字段。
  data.is_start_process
    boolean    是否启动流程
  data.ticket_id
    string    被更新的变更单单号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "history_info": null,
    "ticket_info": {
      "enum_data_list": [],
      "is_return_full_info": false,
      "is_start_process": true,
      "is_start_process_async": true,
      "is_update_null": false,
      "sub_tickets": [],
      "ticket_id": "CM202506261919380164485133"
    }
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
