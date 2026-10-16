# ListSnapshotStatistics

查询快照统计信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/snapshots/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListSnapshotStatistics --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.[N].name
    string    **参数解释**：
    资源统计信息名称。
    **取值范围**：
    storage.free：免费容量。
    storage.paid：付费容量。
    storage.used：已用容量。
  statistics.[N].value
    number    **参数解释**：
    资源统计信息值。
    **取值范围**：
    不涉及。
  statistics.[N].unit
    string    **参数解释**：
    资源统计信息单位。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "name": "storage.free",
      "unit": "GB",
      "value": 300
    },
    {
      "name": "storage.paid",
      "unit": "GB",
      "value": 0
    },
    {
      "name": "storage.used",
      "unit": "GB",
      "value": 128.5
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
