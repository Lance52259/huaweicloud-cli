# ShowHpcCacheTask

查询数据导入导出任务详情

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud SFSTurbo ShowHpcCacheTask --cli-profile=profileName --project_id=value --share_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  type
    string    任务类型
  status
    string    任务状态
  src_target
    string    联动目录名称
  src_prefix
    string    导入导出任务的源端路径前缀
  dest_target
    string    和src_target保持一致
  dest_prefix
    string    和src_prefix保持一致
  start_time
    string    任务开始时间
  end_time
    string    任务结束时间
  message
    string    任务执行结果信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dest_prefix": "input/datasets/",
  "dest_target": "sfs-link-directory",
  "end_time": "",
  "message": "",
  "src_prefix": "input/datasets/",
  "src_target": "sfs-link-directory",
  "start_time": "2023-09-02T15:04:05",
  "status": "DOING",
  "task_id": "7bd2a9b6-xxxx-4605-xxxx-512d636001b0",
  "type": "import_metadata"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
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
