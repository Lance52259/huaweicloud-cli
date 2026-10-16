# ListEps

查询所有集群的企业项目信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/enterprise-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：
    分页大小，默认10。
    **约束限制**：
    不涉及。
    **取值范围**：
    有效值大于等于1。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListEps --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  resources.[N].eps_id
    string    **参数解释**：
    企业项目ID。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    分页总条数。
    **取值范围**：
    大于等于0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "cluster_id": "9967c918-98df-4344-b945-d43396b2570d",
      "eps_id": "0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
