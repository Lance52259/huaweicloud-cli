# ListProjectUsers

当项目中的用户数量较多时，分页查询指定项目下的用户列表，包含用户名和角色等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/projects/{{project_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_id
    required    string    query    **参数解释**:
    仓库id。可在私有库仓库**概览**界面查看。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --page_no
    optional    integer    query    **参数解释**:
    分页查询的页数。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值2147483647。
    **默认取值**:
    1
  --page_size
    optional    integer    query    **参数解释**:
    分页查询的每页数据量。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值100。
    **默认取值**:
    10
  --scene
    optional    string    query    **参数解释**:
    scene。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListProjectUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListProjectUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "repo_id": "value",
    "scene": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListProjectUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.total
    integer    **参数解释**:
    用户数量。
    **取值范围**:
    不涉及。
  result.list.[N].user_id
    string    **参数解释**:
    用户id。
    **取值范围**:
    不涉及。
  result.list.[N].domain_id
    string    **参数解释**:
    租户id。
    **取值范围**:
    不涉及。
  result.list.[N].user_name
    string    **参数解释**:
    用户名。
    **取值范围**:
    不涉及。
  result.list.[N].repo_id
    string    **参数解释**:
    仓库id。
    **取值范围**:
    不涉及。
  result.list.[N].privilege
    string    **参数解释**:
    权限信息。
    **取值范围**:
    不涉及。
  result.list.[N].role_id
    string    **参数解释**:
    角色id。
    **取值范围**:
    不涉及。
  result.list.[N].role_name
    string    **参数解释**:
    角色名称。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "list": [
      {
        "domain_id": "string",
        "privilege": "string",
        "repo_id": "string",
        "role_id": "string",
        "role_name": "string",
        "user_id": "string",
        "user_name": "string"
      }
    ],
    "total": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
