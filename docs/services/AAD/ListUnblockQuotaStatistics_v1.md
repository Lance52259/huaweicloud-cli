# ListUnblockQuotaStatistics

查询解封配额

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/unblockservice/{{domain_id}}/unblock-quota-statistics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户id
```

## 请求示例

```bash
hcloud AAD ListUnblockQuotaStatistics/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    用户类型：common_user , native_protection_user
  total_unblocking_quota
    integer    解封总配额
  remaining_unblocking_quota
    integer    剩余解封配额
  unblocking_quota_today
    integer    今日解封配额
  remaining_unblocking_quota_today
    integer    今日剩余解封配额
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "remaining_unblocking_quota": 100,
  "remaining_unblocking_quota_today": 4,
  "total_unblocking_quota": 103,
  "type": "self_unblocking_user",
  "unblocking_quota_today": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
