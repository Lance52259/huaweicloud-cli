# ValidateTrainingJobName

校验训练作业名称接口用于校验ModelArts平台上创建训练作业的名称是否重复。
该接口适用于以下场景：当用户需要创建训练作业时，可以通过此接口校验训练作业名称是否存在，新创建的名称不存在时才能创建成功。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-job-names`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_name
    required    string    query    **参数解释**：训练作业名称。
    **约束限制**：1 - 64字符，字母、数字、下划线和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。获取方法请参见[[查询工作空间列表](ListWorkspace.xml)](tag:hc,hk)。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
```

## 请求示例

```bash
hcloud ModelArts ValidateTrainingJobName --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_duplicate
    boolean    训练作业名称是否重复，true表示已存在，false表示不存在。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_duplicate": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
