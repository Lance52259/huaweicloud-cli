# ShowProjectStorageInfo

查询项目下的制品存储容量，包含已使用存储容量和文件数量等信息。在项目管理中，可以使用该接口监控项目下的制品存储情况，以确保资源的有效利用。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/{{project_id}}/storage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --parent_id
    optional    string    query    **参数解释**：
    parent_id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowProjectStorageInfo --cli-profile=profileName --project_id=value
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
  result.used_space_length
    integer    **参数解释**:
    使用空间（字节）。
    **取值范围**:
    不涉及。
  result.used_space
    string    **参数解释**:
    使用空间（带单位）。
    **取值范围**:
    不涉及。
  result.files_count
    integer    **参数解释**:
    文件数量。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "files_count": 0,
    "used_space": "string",
    "used_space_length": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
