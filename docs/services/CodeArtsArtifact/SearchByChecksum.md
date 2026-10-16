# SearchByChecksum

通过checksum搜索文件

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/search/checksum`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --checksum
    required    string    query    checksum
  --format
    optional    string    query    仓库类型
  --in_project
    optional    string    query    是否在项目中
  --page_no
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页条数
  --project_id
    optional    string    query    项目id
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact SearchByChecksum --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact SearchByChecksum --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "checksum": "value",
    "format": "value",
    "in_project": "value",
    "page_no": 1,
    "page_size": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact SearchByChecksum --cli-profile=profileName --cli-jsonInput=request.json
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
  result.[N].name
    string    **参数解释**：
    文件名。
    **取值范围**：
    不涉及。
  result.[N].relativePath
    string    **参数解释**：
    文件相对路径。
    **取值范围**：
    不涉及。
  result.[N].repo
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.[N].repoName
    string    **参数解释**：
    仓库名。
    **取值范围**：
    不涉及。
  result.[N].displayName
    string    **参数解释**：
    展示名称。
    **取值范围**：
    不涉及。
  result.[N].repoType
    string    **参数解释**：
    制品类型。
    **取值范围**：
    不涉及。
  result.[N].createdBy
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.[N].createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.[N].created
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  result.[N].modified
    string    **参数解释**：
    修改时间。
    **取值范围**：
    不涉及。
  result.[N].oldRepoId
    string    **参数解释**：
    旧仓库ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "created": "string",
      "createdBy": "string",
      "createdUserName": "string",
      "displayName": "string",
      "modified": "string",
      "name": "string",
      "oldRepoId": "string",
      "relativePath": "string",
      "repo": "string",
      "repoName": "string",
      "repoType": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
