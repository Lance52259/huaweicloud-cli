# ShowNodes

查询表相关的作业算子列表，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/table/{{guid}}/node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --guid
    required    string    path    资产guid
```

## 请求示例

```bash
hcloud DataArtsStudio ShowNodes --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].task_id
    string    作业算子id
  [N].job_name
    string    作业算子名称
  [N].workspace_id
    string    作业算子所在空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "job_name": "ETL_Job_dli2dws",
    "task_id": "937987",
    "workspace_id": "b88c445407b24283aa949f9833a38fd8"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
