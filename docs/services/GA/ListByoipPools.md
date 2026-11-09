# ListByoipPools

查询自带IP地址池列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/byoip-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  byoip_pools.[N].id
    string    自带IP地址池ID。
  byoip_pools.[N].cidr
    string    自带IP地址池的IP网段。
  byoip_pools.[N].ip_type
    string    IP地址类型。
    取值范围：IPV4、IPV6
  byoip_pools.[N].created_at
    string    创建时间。
  byoip_pools.[N].updated_at
    string    更新时间。
  byoip_pools.[N].area
    string    地区，取值：
    - OUTOFCM：中国大陆以外
    - CM：中国大陆
  byoip_pools.[N].domain_id
    string    租户ID。
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页。
  page_info.current_count
    integer    当前列表中资源数量。
```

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
