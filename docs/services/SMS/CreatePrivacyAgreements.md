# CreatePrivacyAgreements

同意隐私协议接口。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/privacy-agreements`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud SMS CreatePrivacyAgreements --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    请求成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
