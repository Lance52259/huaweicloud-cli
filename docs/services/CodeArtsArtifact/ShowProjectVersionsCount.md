# ShowProjectVersionsCount

当发布库版本众多时，用户可根据项目ID查询对应发布库的版本数量，以便于管理和跟踪不同版本的发布情况。该接口支持通过版本名称过滤。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/versions/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --build_version
    optional    string    query    **参数解释**：
    发布库版本的名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    英文字母、数字、特殊字符支持中划线、下划线和英文句号，长度为1-128个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowProjectVersionsCount --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    查询项目下的版本数量成功或失败的状态。
    **取值范围**：
    - success：查询项目下的版本数量成功。
    - error：查询项目下的版本数量失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求的唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.count
    integer    **参数解释**： 
    项目下的版本数量。
    **取值范围**： 
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "count": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
