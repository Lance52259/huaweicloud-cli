# ListHyperinstanceGroup

查询hyperinstance-group详情列表

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/hyperinstance/groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ListHyperinstanceGroup --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：1 - 2097152
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：1 - 2097152
  size
    integer    **参数解释**：每一页的数量。设置查询时每页返回的最大实例数量，此值将直接影响到返回数据的量。调整此值可以优化查询性能或提高单次请求的信息量。
    **取值范围**：1 - 1024
  total
    integer    **参数解释**：总的记录数量。表示当前查询条件下，满足条件的实例总数。此字段用于用户了解数据的整体规模。
    **取值范围**：1 - 2147483647
  data.[N].id
    string    **参数解释**：hyperinstance-group ID。
    **默认取值**：不涉及。
  data.[N].name
    string    **参数解释**：hyperinstance-group名称。
    **默认取值**：不涉及。
  data.[N].npu_count_limit
    string    **参数解释**：npu数量限制。
    **默认取值**：不涉及。
  data.[N].npu_count
    string    **参数解释**：npu数量。
    **默认取值**：不涉及。
  data.[N].hyperinstance_cluster_id
    string    **参数解释**：超节点集群ID。
    **默认取值**：不涉及。
  data.[N].created_at
    integer    **参数解释**：创建时间。
    **默认取值**：不涉及。
  data.[N].updated_at
    integer    **参数解释**：更新时间。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "created_at": "2026-07-07T10:00:00",
      "hyperinstance_cluster_id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
      "id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
      "name": "test-hyperinstance-group",
      "npu_count": 4,
      "npu_count_limit": 8,
      "updated_at": "2026-07-07T12:00:00"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
