# ListHyperinstanceGroupsCapacity

查询超节点hyperinstance-groups容量测算结果

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/hyperinstance/group-capacity-evaluations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    **参数解释**：可用区。
    **默认取值**：不涉及。
  --hyperinstance_group_ids.[N]
    required    array<string>    body    **参数解释**：hyperinstance-group ID列表。
    **默认取值**：不涉及。
    **取值范围**：1-5
  --resource_flavor
    required    string    body    **参数解释**：规格名称。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListHyperinstanceGroupsCapacity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListHyperinstanceGroupsCapacity --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "string",
    "hyperinstance_group_ids": [
      {}
    ],
    "resource_flavor": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListHyperinstanceGroupsCapacity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  capacities.[N].availability_zone
    string    **参数解释**：可用区。
    **默认取值**：不涉及。
  capacities.[N].hyperinstance_group_id
    string    **参数解释**：hyperinstance-group ID。
    **默认取值**：不涉及。
  capacities.[N].hyperinstance_group_name
    string    **参数解释**：hyperinstance-group名称。
    **默认取值**：不涉及。
  capacities.[N].hyperinstance_cluster_id
    string    **参数解释**：超节点集群ID。
    **默认取值**：不涉及。
  capacities.[N].resource_flavor
    string    **参数解释**：规格名称。
    **默认取值**：不涉及。
  capacities.[N].is_sold_out
    boolean    **参数解释**：是否售罄。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacities": [
    {
      "availability_zone": "cn-north-7c",
      "hyperinstance_cluster_id": "39ce0093-54f7-11f1-b667-0255ac100069",
      "hyperinstance_group_id": "group-001",
      "hyperinstance_group_name": "test-group-1",
      "is_sold_out": false,
      "resource_flavor": "test.modelarts.vm.cpu.8ud.s7.small.11"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
