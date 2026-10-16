# ListHpcCacheTasks

查询数据导入导出任务列表

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --end_time
    optional    string    query    end_time
  --limit
    optional    integer    query    limit，默认值为 1000
  --offset
    optional    integer    query    offset，默认值为 0
  --start_time
    optional    string    query    start_time
  --status
    optional    string    query    任务状态
  --type
    optional    string    query    任务类型
```

## 请求示例

1. 执行 `hcloud SFSTurbo ListHpcCacheTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo ListHpcCacheTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "share_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud SFSTurbo ListHpcCacheTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务ID
  tasks.[N].type
    string    任务类型
  tasks.[N].status
    string    任务状态
  tasks.[N].src_target
    string    联动目录名称
  tasks.[N].src_prefix
    string    导入导出任务的源端路径前缀
  tasks.[N].dest_target
    string    和src_target保持一致
  tasks.[N].dest_prefix
    string    和src_prefix保持一致
  tasks.[N].start_time
    string    任务开始时间
  tasks.[N].end_time
    string    任务结束时间
  tasks.[N].message
    string    任务执行结果信息
  count
    integer    任务数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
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
      "type": "import"
    }
  ]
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
