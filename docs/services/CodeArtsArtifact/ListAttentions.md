# ListAttentions

查询关注列表

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/attention/artifacts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页大小
  --project_id
    optional    string    query    项目id
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListAttentions --cli-profile=profileName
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
  result.totalRecords
    integer    **参数解释**：
    总记录数。
    **取值范围**：
    不涉及。
  result.totalPages
    integer    **参数解释**：
    总页数。
    **取值范围**：
    不涉及。
  result.data.[N].id
    string    **参数解释**：
    序号。
    **取值范围**：
    不涉及。
  result.data.[N].domainId
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  result.data.[N].repositoryId
    string    **参数解释**：
    仓库ID。
    **取值范围**：
    不涉及。
  result.data.[N].repositoryName
    string    **参数解释**：
    仓库名称。
    **取值范围**：
    不涉及。
  result.data.[N].format
    string    **参数解释**：
    制品类型。
    **取值范围**：
    maven2|docker|npm|go|pypi|rpm|composer|debian|conan|nuget|docker2|cocoapods|ohpm|generic。
  result.data.[N].policy
    string    **参数解释**：
    仓库策略。
    **取值范围**：
    - release：正式仓库。
    - snapshot：快照仓库。
  result.data.[N].artifactId
    string    **参数解释**：
    关注的组件序号。
    **取值范围**：
    不涉及。
  result.data.[N].path
    string    **参数解释**：
    关注的组件路径。
    **取值范围**：
    不涉及。
  result.data.[N].modifiedUserName
    string    **参数解释**：
    修改人名称。
    **取值范围**：
    不涉及。
  result.data.[N].modifiedUserId
    string    **参数解释**：
    修改人ID。
    **取值范围**：
    不涉及。
  result.data.[N].userId
    string    **参数解释**：
    用户id。
    **取值范围**：
    只能由英文字母、数字组成，且长度为32个字符。
  result.data.[N].modifiedTime
    string    **参数解释**：
    修改时间，时间格式：yyyy-MM-dd HH:mm:ss。
    **取值范围**：
    不涉及。
  result.data.[N].region
    string    **参数解释**：
    区域。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": [
      {
        "artifactId": "string",
        "domainId": "string",
        "format": "string",
        "id": "string",
        "modifiedTime": "string",
        "modifiedUserId": "string",
        "modifiedUserName": "string",
        "path": "string",
        "policy": "string",
        "region": "string",
        "repositoryId": "string",
        "repositoryName": "string",
        "userId": "string"
      }
    ],
    "totalPages": 0,
    "totalRecords": 0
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
