# CreateFsTask

创建文件系统异步任务，仅支持异步查询目录资源使用情况，API请求路径的feature取值为dir-usage，以下简称为DU任务。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --feature
    required    string    path    任务类型。当前仅支持取值"dir-usage"。
  --share_id
    required    string    path    文件系统id
  --path
    required    string    body    文件系统内合法的目录全路径。单层目录长度不允许超过255，全路径长度不允许超过4096。
```

## 请求示例

```bash
hcloud SFSTurbo CreateFsTask --cli-profile=profileName --project_id=value --feature=value --share_id=value --path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "d651ea2b-2b20-4c6d-8bbf-2adcec18dac9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0123",
  "errMsg": "feature invalid"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
