# DeletePublisher

删除发布商

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{domain_id}}/publisher/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --publisher_unique_id
    required    string    query    发布商ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline DeletePublisher --cli-profile=profileName --domain_id=value --publisher_unique_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
