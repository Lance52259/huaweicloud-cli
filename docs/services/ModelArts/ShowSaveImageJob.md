# ShowSaveImageJob

查询训练作业镜像保存任务。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/save-image-job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    训练作业的任务名称。可从训练作业详情中的status.tasks字段中获取。
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
```

## 请求示例

```bash
hcloud ModelArts ShowSaveImageJob --cli-profile=profileName --project_id=value --task_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    镜像名称，长度限制512个字符，支持小写字母、数字、中划线、下划线和点。
  namespace
    string    镜像所属组织，可以在SWR控制台“组织管理”创建和查看。
  tag
    string    镜像tag，长度限制64个字符， 支持大小写字母、数字、中划线、下划线和点。
  description
    string    该镜像所对应的描述信息，长度限制512个字符。
  status
    string    镜像状态。枚举值如下：
    - INIT：初始化。
    - CREATING：镜像保存中，此时训练作业不可用。
    - CREATE_FAILED：镜像保存失败。
    - ACTIVE：镜像保存成功，保存的镜像可以在SWR控制台查看，同时可以基于保存的镜像创建训练作业。
  message
    string    镜像创建的时间，UTC毫秒。
  create_time
    integer    镜像保存操作过程中，展示构建信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1686718209968,
  "description": "hello world!",
  "message": "building",
  "name": "imagesave",
  "namespace": "dev",
  "status": "ACTIVE",
  "tag": 0.1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
