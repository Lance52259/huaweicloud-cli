# ShowFileTree

查询仓库文件夹目录

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{repo_name}}/file-tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_name
    required    string    path    仓库名称
  --tenant_id
    required    string    path    租户id
  --path
    required    string    query    仓库中路径
  --instance_id
    optional    string    query    实例id
  --is_recycle_bin
    optional    boolean    query    是否是回收站文件
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ShowFileTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ShowFileTree --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "repo_name": "value",
    "tenant_id": "value"
  },
  "query": {
    "instance_id": "value",
    "is_recycle_bin": true,
    "path": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ShowFileTree --cli-profile=profileName --cli-jsonInput=request.json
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
  result.uploadAccess
    string    **参数解释**:
    上传权限。
    **取值范围**:
    true：有权限。
    false：无权限。
  result.total
    string    **参数解释**:
    总数。
    **取值范围**:
    不涉及。
  result.uri
    string    **参数解释**:
    父路径。
    **取值范围**:
    不涉及。
  result.created
    string    **参数解释**:
    创建时间。
    **取值范围**:
    不涉及。
  result.children.[N].name
    string    **参数解释**:
    文件或文件夹名称。
    **取值范围**:
    不涉及。
  result.children.[N].uri
    string    **参数解释**:
    访问地址。
    **取值范围**:
    不涉及。
  result.children.[N].path
    string    **参数解释**:
    路径。
    **取值范围**:
    不涉及。
  result.children.[N].modified
    string    **参数解释**:
    更新时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**:
    不涉及。
  result.children.[N].folder
    boolean    **参数解释**:
    是否为文件夹。
    **取值范围**:
    true：文件夹。
    false：文件。
  result.children.[N].modified_by
    string    **参数解释**:
    修改人。
    **取值范围**:
    不涉及。
  result.children.[N].has_child
    boolean    **参数解释**:
    是否存在下一层。
    **取值范围**:
    true：是。
    false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "children": [
      {
        "folder": true,
        "has_child": true,
        "modified": "string",
        "modified_by": "string",
        "name": "string",
        "path": "string",
        "uri": "string"
      }
    ],
    "created": "string",
    "total": "string",
    "uploadAccess": "string",
    "uri": "string"
  },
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
