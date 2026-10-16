# ListObsBuckets

查询OBS桶列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v1.0/dms/obs/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud Kafka ListObsBuckets --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].responseHeaders
    object    **参数解释**：
    响应头。
  [N].originalHeaders
    object    **参数解释**：
    原始响应头。
  [N].statusCode
    integer    **参数解释**：
    状态码。
    **取值范围**：
    不涉及。
  [N].bucketName
    string    **参数解释**：
    桶名。
    **取值范围**：
    不涉及。
  [N].owner
    object    **参数解释**：
    桶拥有者信息。
  [N].creationDate
    integer    **参数解释**：
    桶的创建时间。
    **取值范围**：
    不涉及。
  [N].location
    string    **参数解释**：
    桶所在的区域。
    **取值范围**：
    不涉及。
  [N].clustertype
    string    **参数解释**：
    集群类型。
    **取值范围**：
    不涉及。
  [N].storageClass
    string    **参数解释**：
    存储类型。
    **取值范围**：
    不涉及。
  [N].metadata
    object    **参数解释**：
    元数据。
  [N].acl
    string    **参数解释**：
    桶ACL策略。
    **取值范围**：
    不涉及。
  [N].bucketStorageClass
    string    **参数解释**：
    桶的存储类型。
    **取值范围**：
    - STANDARD：标准存储。
    - WARM：低频访问存储。
    - COLD：归档存储。
    - DEEP_ARCHIVE：深度归档存储（受限公测）。
  [N].bucketType
    string    **参数解释**：
    桶类型。
    **取值范围**：
    不涉及。
  [N].requestId
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "acl": null,
    "bucketName": "test",
    "bucketStorageClass": "STANDARD",
    "bucketType": "OBJECT",
    "clustertype": "",
    "creationDate": 1597993512727,
    "location": "xx-xxx-xx",
    "metadata": {},
    "originalHeaders": {},
    "owner": {},
    "requestId": "8abfa7b372160bfd017216560af83e6e",
    "responseHeaders": {},
    "statusCode": 200,
    "storageClass": null
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
