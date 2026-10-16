# ListMavenUser

分页查询私有库用户列表，包含用户名和用户是否启用等信息。可根据用户名进行过滤。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/repositories/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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
  --user_name
    optional    string    query    **参数解释**:
    用户名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListMavenUser --cli-profile=profileName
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
  result.total_records
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
  result.total_pages
    integer    **参数解释**:
    总页数。
    **取值范围**:
    不涉及。
  result.data.[N]
    array<string>    **参数解释**:
    用户列表。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": [
      {
        "created_time": "string",
        "created_user_id": "string",
        "created_user_name": "string",
        "domain_id": "string",
        "enabled": "string",
        "inner_repo_user_name": "string",
        "modified_time": "string",
        "modified_user_id": "string",
        "modified_user_name": "string",
        "region": "string",
        "repo_number": 0,
        "repo_user_name": "string",
        "status": "string",
        "user_id": "string",
        "user_name": "string",
        "user_type": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
