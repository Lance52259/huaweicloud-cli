# DeleteClassifier

删除分类

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/classifiers/{{classifier_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --classifier_id
    required    string    path    分类映射id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster DeleteClassifier/v1 --cli-profile=profileName --project_id=value --classifier_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  data.success_id_list.[N]
    array<string>    映射id
  data.error_id_list.[N]
    array<string>    映射id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
