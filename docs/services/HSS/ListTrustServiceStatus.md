# ListTrustServiceStatus

获取可信服务状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/setting/account/trusted-services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
```

## 请求示例

```bash
hcloud HSS ListTrustServiceStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trusted_services_enabled
    boolean    **参数解释**:
    可信服务状态
    **取值范围**:
    - true：是。
    - false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "trusted_services_enabled": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
