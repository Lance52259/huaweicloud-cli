# ListHyperinstanceClustersCapacity

查询超节点hyperinstance-clusters逻辑容量测算结果接口用于获取指定超节点集群的逻辑容量测算结果。该接口适用于以下场景：当用户需要了解超节点集群的资源使用情况和容量规划，以便进行资源管理和优化时，可以通过此接口获取逻辑容量测算结果。使用该接口的前提条件是用户已登录并具有查询超节点集群逻辑容量的权限，且指定的超节点集群已存在。查询操作完成后，接口将返回指定超节点集群的逻辑容量测算结果，包括可用容量信息。若用户无权限操作、指定的超节点集群不存在或集群ID无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/hyperinstance/cluster-capacity-evaluations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    body    **参数解释**：可用区。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  --flavor
    optional    string    body    **参数解释**：规格名称。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  --hyperinstance_cluster_ids.[N]
    optional    array<string>    body    **参数解释**：超节点集群ID列表。
    **约束限制**：数组长度0-5，每个元素长度1-128字符。
    **默认取值**：不涉及。
  --resource_flavor
    optional    string    body    **参数解释**：资源规格。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListHyperinstanceClustersCapacity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListHyperinstanceClustersCapacity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone": "value",
    "flavor": "value",
    "hyperinstance_cluster_ids": [
      {}
    ],
    "resource_flavor": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ListHyperinstanceClustersCapacity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  capacities.[N].flavor
    string    **参数解释**：规格名称。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  capacities.[N].availability_zone
    string    **参数解释**：可用区ID。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  capacities.[N].hyperinstance_cluster_id
    string    **参数解释**：超节点集群ID。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  capacities.[N].hyperinstance_cluster_name
    string    **参数解释**：超节点集群名称。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  capacities.[N].resource_flavor
    string    **参数解释**：资源规格。
    **约束限制**：长度1-65536个字符。
    **默认取值**：不涉及。
  capacities.[N].is_sold_out
    boolean    **参数解释**：售罄状态。
    **约束限制**：布尔值（true/false）。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacities": [
    {
      "availability_zone": "cn-east-3a",
      "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
      "hyperinstance_cluster_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "hyperinstance_cluster_name": "production-cluster-1",
      "is_sold_out": true,
      "resource_flavor": "gpu.8xlarge"
    },
    {
      "availability_zone": "cn-east-3b",
      "flavor": "kat3ne-16.96xlarge.16.1600t.matrix",
      "hyperinstance_cluster_id": "b2c3d4e5-f6a7-8901-bcde-f23456789012",
      "hyperinstance_cluster_name": "production-cluster-2",
      "is_sold_out": true,
      "resource_flavor": "gpu.16xlarge"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
