# VerifyOrder

验收服务单

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/orders/verify/{{number}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --number
    required    string    path    服务单号
  --comments
    optional    string    body    客户验收意见说明
```

## 请求示例

```bash
hcloud DCOS VerifyOrder --cli-profile=profileName --number=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    标识
  ret_status
    string    状态，successful/error
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string",
  "ret_status": "string"
}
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
