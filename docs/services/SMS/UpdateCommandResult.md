# UpdateCommandResult

迁移Agent调用该接口向SMS服务端反馈指定指令的执行结果。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/sources/{{server_id}}/command_result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --server_id
    required    string    path    上报命令执行结果的命令所对应的服务端ID
  --command_name
    required    string    body    命令名称，分为：START、STOP、DELETE、SYNC、UPLOAD_LOG、RSET_LOG_ACL
  --result
    required    string    body    命令执行结果
    	success代表执行命令成功
    	fail代表命令执行失败
  --result_detail
    required    object    body    JSON格式的命令执行结果，只用于保存数据库，没有其他作用
```

## 请求示例

1. 执行 `hcloud SMS UpdateCommandResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateCommandResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command_name": "value",
    "result": "value",
    "result_detail": "value"
  },
  "path": {
    "server_id": "value"
  }
}
```

```bash
hcloud SMS UpdateCommandResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    上报服务端命令执行结果成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
