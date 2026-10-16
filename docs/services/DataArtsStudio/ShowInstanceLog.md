# ShowInstanceLog

获取任务日志

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/metadata/tasks/{{task_id}}/{{instance_id}}/log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --instance_id
    required    string    path    事例ID
  --task_id
    required    string    path    例ID
  --bridge_id
    required    string    body    桥接作业id
  --classification_id
    optional    string    body    分类作业id
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowInstanceLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowInstanceLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bridge_id": "value",
    "classification_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowInstanceLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_bridge
    boolean    是否开启桥接模式
  enable_profile
    boolean    是否启用配置
  enable_classification
    boolean    是否开启分类
  bridge_status
    string    桥接状态
  profile_status
    string    配置状态
  classification_status
    string    分类状态
  bridge_job_log
    string    桥接作业日志
  profile_job_log
    string    配置作业日志
  classification_job_log
    string    分类作业日志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bridge_job_log": "Start DLI Bridge Job.",
  "bridge_status": "success",
  "classification_job_log": null,
  "classification_status": null,
  "enable_bridge": true,
  "enable_classification": false,
  "enable_profile": false,
  "profile_job_log": null,
  "profile_status": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
