# ListTags

查询标签列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/{{resource_type}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_type
    required    string    path    资源类型，取值范围：
    - ga-accelerators：加速实例
    - ga-listeners：监听器
  --limit
    optional    integer    query    每页返回的个数。
  --offset
    optional    integer    query    偏移量。
```

## 请求示例

```bash
hcloud GA ListTags --cli-profile=profileName --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    匹配的标签键。
  tags.[N].values.[N]
    array<string>    匹配的标签值。
  total_count
    integer    资源总数量。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc9",
  "tags": [
    {
      "key": "tagKey",
      "values": [
        "tagValue"
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
