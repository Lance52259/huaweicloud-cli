# ListBandwidthTypes

查询共享带宽类型列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/share-bandwidth-types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IEC ListBandwidthTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListBandwidthTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IEC ListBandwidthTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
