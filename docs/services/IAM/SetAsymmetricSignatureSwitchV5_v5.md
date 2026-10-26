# SetAsymmetricSignatureSwitchV5

该接口用于设置账号开启或关闭非对称签名功能。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/asymmetric-signature-switch`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --asymmetric_signature.asymmetric_signature_switch
    required    boolean    body    非对称签名开关。
```

## 请求示例

```bash
hcloud IAM SetAsymmetricSignatureSwitchV5/v5 --cli-profile=profileName --asymmetric_signature.asymmetric_signature_switch=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
