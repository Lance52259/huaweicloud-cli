# BatchDeleteTrainingJob

批量删除训练作业接口用于一次性从ModelArts平台上移除多个已创建的训练作业。
该接口适用于以下场景：当用户需要集中清理多个已完成或不再需要的训练作业时，可以通过此接口批量删除，避免逐个调用删除接口。使用该接口的前提条件是待删除的训练作业均已存在、属于同一工作空间，且用户具有删除训练作业的权限。删除操作完成后，训练作业将从平台中永久移除，相关资源和配置也将被清理。若待删除作业数量超过100、作业不存在、作业不属于同一工作空间或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-jobs/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --jobs.[N].kind
    required    string    body    **参数解释**：训练作业类型。
    **取值范围**：
    - job
    - edge_job
    - mrs_job
    - hetero_job
    - autosearch_job
    - diag_job
    - visualization_job
    - federated_pool_job
  --jobs.[N].metadata.id
    required    string    body    **参数解释**：训练作业ID，格式为UUID。
    **约束限制**：不涉及。
    **取值范围**：32位字母、数字与中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts BatchDeleteTrainingJob --cli-profile=profileName --project_id=value --jobs.[N].kind=value --jobs.[N].metadata.id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
