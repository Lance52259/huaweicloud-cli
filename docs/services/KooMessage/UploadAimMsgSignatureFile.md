# UploadAimMsgSignatureFile

该接口用于用户上传创建短信签名所需的营业执照/授权委托书文件。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/sms/signatures/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file_desc
    optional    string    query    文件描述。
  --file
    required    file    formData    营业执照/授权委托书文件。
```

## 请求示例

1. 执行 `hcloud KooMessage UploadAimMsgSignatureFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UploadAimMsgSignatureFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "query": {
    "file_desc": "value"
  }
}
```

```bash
hcloud KooMessage UploadAimMsgSignatureFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_id
    string    文件ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "cec80a6b-95b6-405b-bbab-fbef0f****22"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
