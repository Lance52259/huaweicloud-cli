# UpdateChange

UpdateChange 更新变更单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v2/changes/{{change_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --change_id
    required    string    path    变更单id
  --history_info.action
    optional    string    body    操作类型
  --sub_tickets.[N].change_fail_type
    optional    string    body    变更失败类型
  --sub_tickets.[N].change_result
    optional    string    body    变更结果
  --sub_tickets.[N].comment
    optional    string    body    失败原因描述
  --sub_tickets.[N].is_monitor_found
    optional    boolean    body    是否监控发现
  --sub_tickets.[N].is_rollback_success
    optional    boolean    body    是否回退成功
  --sub_tickets.[N].is_verified_in_change_time
    optional    boolean    body    在时间窗内是否可验证
  --sub_tickets.[N].rollback_end_time
    optional    integer    body    回退结束时间
  --sub_tickets.[N].rollback_start_time
    optional    integer    body    回退开始时间
  --sub_tickets.[N].ticket_id
    optional    string    body    子单ID
  --sub_tickets.[N].verified_docs
    optional    string    body    文档ID
  --ticket_info.phase
    optional    string    body    阶段
  --ticket_info.work_flow_status
    optional    string    body    状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateChange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateChange --skeleton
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
    "change_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateChange --cli-profile=profileName --cli-jsonInput=request.json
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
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
