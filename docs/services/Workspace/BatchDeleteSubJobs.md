# BatchDeleteSubJobs

该接口用于删除子任务，changeAccessVpc，cancelWorkspace，applyWorkspace类型任务不支持删除。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspace-sub-jobs/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --delete_by_status
    optional    string    body    通过任务状态删除，只能删除以下的两种状态 SUCCESS：成功。 FAILED：失败。job_ids和delete_by_status必传一个。
  --job_ids.[N]
    optional    array<string>    body    子任务ID列表，非任务ID，只能删除SUCCESS、FAILED两种状态。job_ids和delete_by_status必传一个。
```

## 请求示例

1. 执行 `hcloud Workspace BatchDeleteSubJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchDeleteSubJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delete_by_status": "value",
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
