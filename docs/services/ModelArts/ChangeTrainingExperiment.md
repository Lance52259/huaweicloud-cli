# ChangeTrainingExperiment

通过实验ID更新训练实验信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/training-experiments/{{experiment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --experiment_id
    required    string    path    训练实验ID。在训练作业创建时获取实验ID。
  --description
    optional    string    body    训练实验描述。
  --name
    optional    string    body    训练实验名称。
```

## 请求示例

```bash
hcloud ModelArts ChangeTrainingExperiment --cli-profile=profileName --project_id=value --experiment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    训练实验名称。
  description
    string    训练实验描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "description",
  "name": "name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
