# ListByoipPools

查询自带IP地址池列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/byoip-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
```

## 请求示例

```bash
hcloud GA ListByoipPools --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "byoip_pools": [
    {
      "area": "OUTOFCM",
      "cidr": "208.188.100.0/24",
      "created_at": "2019-01-08T01:21:37Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "ip_type": "IPV4",
      "updated_at": "2019-01-08T01:21:37Z"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
