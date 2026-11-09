# ListFreeBandwidthPackages

查询租户可使用的同城带宽包列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/free-packages`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC ListFreeBandwidthPackages/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  free_bandwidth_packages.[N]
    array<string>    同城带宽包实例。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "free_bandwidth_packages": [
    {
      "admin_state_up": true,
      "bandwidth": 100,
      "id": "XXX",
      "local_region_id": "region-abc",
      "remote_region_id": "region-abc"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
