# ExecuteTicketAction

变更单审批、撤销以及问题单的所有操作均通过此接口完成。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/{{ticket_type}}/actions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ticket_type
    required    string    path    工单类型，变更单传值change，问题单传值issues_mgmt。
  --action
    optional    string    body    动作名称
  --params
    optional    object    body    当前执行的动作信息
  --task_id
    optional    string    body    任务ID
  --ticket_id
    optional    string    body    执行当前操作的工单单号。
  --user_id
    optional    string    body    用户ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ExecuteTicketAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ExecuteTicketAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "gocm_issues_accepte",
    "params": {
      "level": "issues_level_4000",
      "up_down_grade_reason_comment": "升降级说明信息。",
      "up_down_updated_level": "issues_level_3000"
    },
    "task_id": 1.9410458913044643e+22,
    "ticket_id": "ISU20250704160617014971439",
    "user_id": "xxxx"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ExecuteTicketAction --cli-profile=profileName --cli-jsonInput=request.json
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
