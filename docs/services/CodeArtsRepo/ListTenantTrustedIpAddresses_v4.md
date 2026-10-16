# ListTenantTrustedIpAddresses

获取租户ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenant/trusted-ip-addresses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListTenantTrustedIpAddresses/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "Aug 21, 2023 10:27:09 PM",
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "download_flag": 1,
    "id": 1998,
    "ip_end": "1.1.1.1",
    "ip_range": "1.1.1.1",
    "ip_start": "1.1.1.1",
    "ip_type": 3,
    "order_flag": 0,
    "remark": "",
    "updated_at": "Jul 1, 2024 4:19:31 PM",
    "upload_flag": 1,
    "user_id": 9155,
    "view_flag": 1
  },
  {
    "created_at": "Aug 21, 2023 10:27:09 PM",
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "download_flag": 1,
    "id": 1999,
    "ip_end": "1.1.1.1",
    "ip_range": "1.1.1.1",
    "ip_start": "1.1.1.1",
    "ip_type": 3,
    "order_flag": 0,
    "remark": "",
    "updated_at": "Jul 1, 2024 4:19:31 PM",
    "upload_flag": 1,
    "user_id": 9155,
    "view_flag": 1
  }
]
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
