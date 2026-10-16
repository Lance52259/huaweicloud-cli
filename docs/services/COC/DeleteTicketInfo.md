# DeleteTicketInfo

删除变更单，当变更单为撤销状态下，变更单可进行删除操作。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{ticket_type}}/tickets/{{ticket_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_id
    required    string    path    需要删除的工单单号。
  --ticket_type
    required    string    path    需要操作的工单类型，需要传值change表示需要删除的工单为变更单。
```

## 请求示例

```bash
hcloud COC DeleteTicketInfo --cli-profile=profileName --ticket_id=value --ticket_type=value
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
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "COC.00067003",
  "error_msg": "工单不存在",
  "provider_code": 49
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
