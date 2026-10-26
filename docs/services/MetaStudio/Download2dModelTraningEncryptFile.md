# Download2dModelTraningEncryptFile

下载加密文件

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/digital-human-training-manage/user/encrypt-file-download`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    query    任务id
  --once_token
    required    string    query    一次性token
  --tenant_id
    required    string    query    租户id
```

## 请求示例

```bash
hcloud MetaStudio Download2dModelTraningEncryptFile --cli-profile=profileName --job_id=value --once_token=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
