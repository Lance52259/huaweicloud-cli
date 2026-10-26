# DeleteResourceShare

删除指定的资源共享实例。此操作不会删除实体资源，仅停止向其他账号共享资源。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`DELETE /v1/resource-shares/{{resource_share_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
```

## 请求示例

```bash
hcloud RAM DeleteResourceShare --cli-profile=profileName --resource_share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
