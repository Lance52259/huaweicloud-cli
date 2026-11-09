# ListQuota

查询当前账号的资源共享配额信息。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/resource-shares/quotas`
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
hcloud RAM ListQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额类型。resource_share账号创建资源共享的数量，resource_association资源共享关联的资源数量，principal_association资源共享关联的身份数量，permission_association资源共享关联的权限数量，tag_association资源共享关联的标签数量。
  quotas.resources.[N].quota
    integer    总配额数量。
  quotas.resources.[N].min
    integer    最小配额。
  quotas.resources.[N].max
    integer    最大配额。
  quotas.resources.[N].used
    integer    已使用的配额数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1,
        "min": 0,
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
