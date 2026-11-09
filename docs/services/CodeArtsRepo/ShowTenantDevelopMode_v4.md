# ShowTenantDevelopMode

查看当前租户的开发模式

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenant/develop-mode`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowTenantDevelopMode/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  cr_enable
    boolean    **参数解释：**
    是否开启cr模式。
  repo_encryption_enabled
    boolean    **参数解释：**
    是否开启租户下加密设置。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "cr_enable": true,
  "repo_encryption_enabled": true
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
