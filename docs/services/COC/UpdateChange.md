# UpdateChange

UpdateChange 更新变更单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v2/changes/{{change_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud COC UpdateChange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateChange --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "history_info": {
      "action": "value"
    },
    "sub_tickets": [
      {
        "change_fail_type": "value",
        "change_result": "value",
        "comment": "value",
        "is_monitor_found": true,
        "is_rollback_success": true,
        "is_verified_in_change_time": true,
        "rollback_end_time": 1,
        "rollback_start_time": 1,
        "ticket_id": "value",
        "verified_docs": "value"
      }
    ],
    "ticket_info": {
      "phase": "value",
      "work_flow_status": "value"
    }
  },
  "path": {
    "change_id": "value"
  }
}
```

```bash
hcloud COC UpdateChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
