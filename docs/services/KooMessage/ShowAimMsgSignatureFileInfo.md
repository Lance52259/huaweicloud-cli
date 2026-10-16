# ShowAimMsgSignatureFileInfo

该接口用于用户查询创建短信签名时上传的营业执照/授权委托书文件信息。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/signatures/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file_id
    required    string    query    营业执照/授权委托书文件ID。
  --limit
    optional    string    query    每页显示的条目数量。
  --offset
    optional    string    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

```bash
hcloud KooMessage ShowAimMsgSignatureFileInfo --cli-profile=profileName --file_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_id
    string    文件ID。
  file_name
    string    文件名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "******ab-1390-4268-9463-73db98cdc2e1",
  "file_name": "test.PNG"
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
