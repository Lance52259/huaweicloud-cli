# DownloadHttpSignCert

下载HTTP签名证书

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/notifications/certifications/download/{{certificate_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --certificate_id
    required    string    path    证书文件ID名称，格式为SMN_{RegionID}_{UUID}.pem
```

## 请求示例

```bash
hcloud SMN DownloadHttpSignCert --cli-profile=profileName --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        证书文件。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
