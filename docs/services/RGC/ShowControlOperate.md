# ShowControlOperate

根据操作ID查询返回指定ID的操作状态。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/operation-control-status/{{operation_control_status_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operation_control_status_id
    required    string    path    操作控制策略的请求ID。
```

## 请求示例

```bash
hcloud RGC ShowControlOperate --cli-profile=profileName --operation_control_status_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "control_operation": {
    "end_time": "string",
    "message": "string",
    "operation_control_status_id": "string",
    "operation_type": "string",
    "start_time": "string",
    "status": "string"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
