# CheckTrainingExperiment

校验训练实验名称接口用于新增训练实验前校验训练实验名称是否重复。
该接口适用于以下场景：当用户需要创建新的训练实验时，可以通过此接口校验定义的实验名称是否已存在。使用该接口的前提条件是用户具有创建实验的权限。查询操作完成后，将返回实验名称是否重复的结果。若用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-experiment-names`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --experiment_name
    required    string    query    **参数解释**：实验名称。
    **约束限制**：最大长度64，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。获取方法请参见[查询工作空间列表](ListWorkspace.xml)。
    **约束限制**：存在并使用的工作空间。
    **取值范围**：不涉及。
    **默认取值**：“0”。
```

## 请求示例

```bash
hcloud ModelArts CheckTrainingExperiment --cli-profile=profileName --project_id=value --experiment_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_duplicate
    boolean    **参数解释**：是否重复。
    **约束限制**：不涉及。
    **取值范围**：
    - true：重复
    - false：不重复
    
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_duplicate": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
