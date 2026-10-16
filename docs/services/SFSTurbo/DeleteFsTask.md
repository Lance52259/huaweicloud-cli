# DeleteFsTask

如果异步任务正在执行，则取消并删除任务；否则，删除任务。仅支持删除目录资源使用情况的任务，API请求路径的feature取值为dir-usage，以下简称为DU任务。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --feature
    required    string    path    任务类型。例，DU任务取值为dir-usage
  --share_id
    required    string    path    文件系统ID
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud SFSTurbo DeleteFsTask --cli-profile=profileName --project_id=value --feature=value --share_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0123",
  "errMsg": "feature invalid"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0124",
  "errMsg": "task_id not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
