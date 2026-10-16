# DownloadSslCert

下载实例SSL证书。该接口目前仅针对Redis 6.0[基础版](tag:hws,hws_hk)版本实例。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/ssl-certs/download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS DownloadSslCert --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_name
    string    SSL证书文件名。
  link
    string    SSL证书下载链接。
  bucket_name
    string    保存SSL证书的obs桶名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "bucket_name",
  "file_name": "file_name",
  "link": "https://{bucket_name}.{obs_endpoint}:443/{ssl-XXX}/{file_name}?AWSAccessKeyId=XXX\u0026Expires=XXX\u0026Signature=XXX"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4201",
  "error_msg": "Do not support SSL."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DCS.5010",
  "error_msg": "Failed to operate SSL in database."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
