# ListTenantTrustedIpAddresses

获取租户ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenant/trusted-ip-addresses`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    ip白名单id。
  [N].user_id
    integer    **参数解释：**
    用户id。
  [N].domain_id
    string    **参数解释：**
    租户id。
  [N].ip_range
    string    **参数解释：**
    ip范围。
  [N].ip_type
    integer    **参数解释：**
    格式类型。
    - 0，表示指定IP。
    - 1，表示ip范围。
    - 2，表示CIDR。
  [N].ip_start
    string    **参数解释：**
    起始ip。
  [N].ip_end
    string    **参数解释：**
    结束ip。
  [N].view_flag
    integer    **参数解释：**
    是否允许访问代码仓库。
    - 0，表示禁止访问。
    - 1，表示允许访问。
  [N].download_flag
    integer    **参数解释：**
    是否允许下载代码。
    - 0，表示禁止下载。
    - 1，表示允许下载。
  [N].upload_flag
    integer    **参数解释：**
    是否允许提交代码。
    - 0，表示禁止提交。
    - 1，表示允许提交。
  [N].remark
    string    **参数解释：**
    备注。
    **取值范围：**
    字符串长度不少于0，不超过200。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **参数解释：**
    MMM dd, yyyy hh:mm:ss a
  [N].updated_at
    string    **参数解释：**
    更新时间。
    **参数解释：**
    MMM dd, yyyy hh:mm:ss a
  [N].order_flag
    integer    **参数解释：**
    排序。
    - 0，表示默认规则。
    - 1，表示自定义规则。
```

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
