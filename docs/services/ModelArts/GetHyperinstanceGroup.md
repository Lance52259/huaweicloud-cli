# GetHyperinstanceGroup

查询HyperGroup详情接口用于在系统中查询Hyper Group详情。该接口适用于以下场景：当用户需要查询Hyper Group详情，可以通过此接口完成。使用该接口的前提条件是用户已登录并具有查询Hyper Group的权限，且系统中已配置了必要的资源。查询会返回超平面网络的详细信息，包括ID、名称、参数面网络ID等。若用户无权限操作、系统中缺少必要的资源或配置参数无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/hyperinstance/groups/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：需查询的hyperinstance-group ID。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts GetHyperinstanceGroup --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：hyperinstance-group ID。
    **默认取值**：不涉及。
  name
    string    **参数解释**：hyperinstance-group名称。
    **默认取值**：不涉及。
  npu_count_limit
    integer    **参数解释**：npu数量限制。
    **默认取值**：不涉及。
  npu_count
    integer    **参数解释**：npu数量。
    **默认取值**：不涉及。
  hyperinstance_cluster_id
    string    **参数解释**：超节点集群ID。
    **默认取值**：不涉及。
  created_at
    integer    **参数解释**：创建时间。
    **默认取值**：不涉及。
  updated_at
    integer    **参数解释**：更新时间。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1787191503745,
  "hyperinstance_cluster_id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
  "id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
  "name": "test-hyperinstance-group",
  "npu_count": 4,
  "npu_count_limit": 8,
  "updated_at": 1787191503745
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
