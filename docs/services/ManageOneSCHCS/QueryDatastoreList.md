# QueryDatastoreList

查询存储列表，供弹性云服务器和云硬盘申请使用。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcevs/datastores`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_infra_id
    required    string    query    云资源池ID。
  --cluster_id
    optional    string    query    集群ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryDatastoreList --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastores": [
    {
      "actualCapacityGB": "208",
      "actualFreeSizeGB": "197",
      "capacityGB": "208",
      "freeSizeGB": "197",
      "hosts": [
        "urn:sites:310C06F5:hosts:351"
      ],
      "id": "urn:sites:310C06F5:datastores:4",
      "isThin": true,
      "mediaType": null,
      "name": "st02",
      "status": "NORMAL",
      "storageType": "LOCALPOME",
      "usedSizeGB": "0"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
