# ShowTenantKmsGrant

获取当前租户委托授权KMS状态

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenants/{{tenant_id}}/repo-encryption/kms-grant`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenant_id
    required    string    path    **参数解释：**
    租户id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowTenantKmsGrant/v4 --cli-profile=profileName --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  tenant_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  assumed
    boolean    **参数解释：**
    是否有委托和授权。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "assumed": true,
  "tenant_id": "159b65b41ead484d8ddff250a4731781"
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
