# UnsubscribeCertificate

退订证书。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`DELETE /v3/scm/certificates/{{cert_id}}/unsubscribe`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cert_id
    required    string    path    证书id。
```

## 请求示例

```bash
hcloud SCM UnsubscribeCertificate --cli-profile=profileName --cert_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  unsubscribe_results
    string    退订结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "unsubscribe_results": "SUCCESS"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
