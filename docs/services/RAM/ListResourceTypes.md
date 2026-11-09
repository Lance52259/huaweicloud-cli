# ListResourceTypes

查询已对接云服务的资源类型和区域等信息。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/resource-types`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RAM ListResourceTypes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_types.[N].region_id
    string    资源所在区域名称。
  resource_types.[N].resource_type
    string    资源类型名称。
  page_info.previous_marker
    string    上一页的页面标识。
  page_info.next_marker
    string    下一页的页面标识。
  page_info.current_count
    integer    页面数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "resource_types": [
    {
      "region_id": "string",
      "resource_type": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
