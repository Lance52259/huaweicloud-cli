# ListCertificateAuthorityObsBucket

查询OBS桶列表。
> 只有用户创建了委托授权，方可使用此接口。创建委托授权参见本文档：**证书吊销处理>创建委托**。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificate-authorities/obs/buckets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCM ListCertificateAuthorityObsBucket --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    OBS桶总数。
  obs_buckets.[N].bucket_name
    string    桶名称。
  obs_buckets.[N].create_time
    integer    创建时间,格式为时间戳（毫秒级）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "obs_buckets": [
    {
      "bucket_name": "admin1",
      "create_time": 1554867690718
    },
    {
      "bucket_name": "admin3",
      "create_time": 1554949519646
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
