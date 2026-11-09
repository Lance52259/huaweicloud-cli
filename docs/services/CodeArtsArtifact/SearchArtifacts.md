# SearchArtifacts

统筹搜索

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`POST /cloudartifact/v5/tree/repos/artifacts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --artifact_name
    required    string    body    搜索制品名称
  --artifact_type
    optional    string    body    制品类型
  --in_project
    optional    boolean    body    是否在项目中
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页条数
  --project_id
    optional    string    body    项目id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact SearchArtifacts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact SearchArtifacts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "artifact_name": "demo.jar",
    "artifact_type": "maven2",
    "in_project": true,
    "page_no": 1,
    "page_size": 10,
    "project_id": "035a1e9da3074adfb57acd1da494d736"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact SearchArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  result.artifacts.[N].name
    string    **参数解释**：
    文件名。
    **取值范围**：
    不涉及。
  result.artifacts.[N].relativePath
    string    **参数解释**：
    文件相对路径。
    **取值范围**：
    不涉及。
  result.artifacts.[N].repo
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.artifacts.[N].repoName
    string    **参数解释**：
    仓库名。
    **取值范围**：
    不涉及。
  result.artifacts.[N].displayName
    string    **参数解释**：
    展示名称。
    **取值范围**：
    不涉及。
  result.artifacts.[N].repoType
    string    **参数解释**：
    制品类型。
    **取值范围**：
    不涉及。
  result.artifacts.[N].createdBy
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  result.artifacts.[N].createdUserName
    string    **参数解释**：
    创建人名称。
    **取值范围**：
    不涉及。
  result.artifacts.[N].created
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  result.artifacts.[N].modified
    string    **参数解释**：
    修改时间。
    **取值范围**：
    不涉及。
  result.artifacts.[N].oldRepoId
    string    **参数解释**：
    旧仓库ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "artifacts": [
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
    ]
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
