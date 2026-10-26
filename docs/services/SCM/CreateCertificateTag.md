# CreateCertificateTag

创建标签。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    证书id。
  --tag.key
    optional    string    body    标签键。
  --tag.value
    optional    string    body    标签值。
```

## 请求示例

```bash
hcloud SCM CreateCertificateTag --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desc
    string    请求结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desc": "success"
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
