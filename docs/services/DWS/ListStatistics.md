# ListStatistics

查询当前可用资源数量，其中包括“可用集群和总集群（个）”、“可用节点和总节点（个）”、“总容量（GB）”。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWS ListStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.[N].name
    string    **参数解释**：
    资源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    - cluster.total：总集群（个）。
    - cluster.normal：可用集群（个）。
    - instance.total：总节点（个）。
    - instance.normal：可用节点（个）。
    - storage.total：总容量（GB）。
    
    **默认取值**：
    不涉及。
  statistics.[N].value
    number    **参数解释**：
    资源数量值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  statistics.[N].unit
    string    **参数解释**：
    资源数量单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "name": "cluster.total",
      "unit": null,
      "value": 3
    },
    {
      "name": "cluster.normal",
      "unit": null,
      "value": 3
    },
    {
      "name": "instance.total",
      "unit": null,
      "value": 9
    },
    {
      "name": "instance.normal",
      "unit": null,
      "value": 9
    },
    {
      "name": "storage.total",
      "unit": "GB",
      "value": 1800
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
