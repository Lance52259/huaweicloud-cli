# ListBandwidthTypes

查询共享带宽类型列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/share-bandwidth-types`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --bandwidth_type
    optional    string    query    带宽支持类型。
  --limit
    optional    integer    query    查询的数目，取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。
  --site_id
    optional    string    query    边缘站点ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC ListBandwidthTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListBandwidthTypes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "bandwidth_type": "value",
    "limit": 1,
    "offset": 1,
    "site_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC ListBandwidthTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  share_bandwidth_types.[N].name
    string    共享带宽类型名称
  share_bandwidth_types.[N].bandwidth_type
    string    共享带宽类型
  share_bandwidth_types.[N].site_id
    string    站点ID
  count
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "share_bandwidth_types": [
    {
      "bandwidth_type": "CU_cn-west-chengdu",
      "name": "成都联通",
      "site_id": "6813be76-7322-11ea-9ce0-286ed488d287"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
