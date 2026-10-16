# ShowResourceStatistics

该接口用于查询资源统计信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/resource-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --namespace
    optional    string    query    **参数解释**：
    命名空间。
    **约束限制**：
    不涉及。
    **取值范围**：
    固定值dws。
    **默认取值**：
    dws。
```

## 请求示例

```bash
hcloud DWS ShowResourceStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_statistics.active
    integer    **参数解释**：
    活跃资源。
    **取值范围**：
    不涉及。
  cluster_statistics.total
    integer    **参数解释**：
    总资源。
    **取值范围**：
    不涉及。
  node_statistics.active
    integer    **参数解释**：
    活跃资源。
    **取值范围**：
    不涉及。
  node_statistics.total
    integer    **参数解释**：
    总资源。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_statistics": {
    "active": 2,
    "total": 2
  },
  "node_statistics": {
    "active": 6,
    "total": 36
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
