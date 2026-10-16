# ShowQuota

查询当前用户域名、刷新文件、刷新目录和预热的配额

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/quota`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CDN ShowQuota/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].quota_limit
    integer    配额上限。
  quotas.[N].type
    string    配额类型。
  quotas.[N].used
    integer    已使用配额数。
  quotas.[N].user_domain_id
    string    域名所属用户的domain_id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota_limit": 2000,
      "type": "file_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 2000,
      "type": "dir_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 1000,
      "type": "preheat",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 100,
      "type": "domain",
      "used": 4,
      "user_domain_id": "0b672************************ae0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
