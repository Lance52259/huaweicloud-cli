# RunIefJobActionCallBack

该API用于处理IEF Flink作业action回调信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/edgesrv/messages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --message_id
    required    string    body    消息id
  --state.phase
    optional    string    body    -
  --state.reason
    optional    string    body    -
```

## 请求示例

```bash
hcloud DLI RunIefJobActionCallBack --cli-profile=profileName --project_id=value --message_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "边缘Flink作业Action回调成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.28204",
  "error_msg": "边缘Flink作业Action回调失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
