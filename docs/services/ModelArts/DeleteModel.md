# DeleteModel

删除AI应用，根据AI应用ID删除指定AI应用，cascade取值为true时除了删除AI应用ID指定的AI应用，还会删除其他与指定AI应用同名不同版本的AI应用；默认只删除当前AI应用ID所对应的AI应用。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/models/{{model_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_id
    required    string    path    需要删除的AI应用ID。
  --cascade
    optional    boolean    query    是否级联删除。默认为false，只删除当前模型ID所对应的模型。取值为true时除了删除模型ID指定的模型，还会删除与指定模型同名不同版本的所有模型。一次最多删除20个模型，超过的模型不删除。
```

## 请求示例

```bash
hcloud ModelArts DeleteModel --cli-profile=profileName --project_id=value --model_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_success_list.[N]
    array<string>    删除成功的模型id列表。
  delete_failed_list.[N].error_msg
    string    删除该模型失败的错误提示信息。
  delete_failed_list.[N].error_code
    string    删除该模型失败的错误码。
  delete_failed_list.[N].model_id
    string    删除失败的模型id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_failed_list": [
    {
      "error_code": "ModelArts.3009",
      "error_msg": "Failed to delete model, model（759645d9-3672-4db1-bb6d-49ed58b84e10) already deploy service.",
      "model_id": "e527d311-a947-46da-a6e0-66c49945dfaa"
    }
  ],
  "delete_success_list": [
    "10eb0091-887f-4839-9929-cbc884f1e20e"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
