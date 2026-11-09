# ShowOrganizationShare

检索是否启用与组织共享资源。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/organization-share`
- 全局服务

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
hcloud RAM ShowOrganizationShare --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    如果为"true"，则表示启用与组织的共享。默认为"false"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
