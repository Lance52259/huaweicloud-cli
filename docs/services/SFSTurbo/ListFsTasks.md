# ListFsTasks

获取文件系统异步任务列表。仅支持查询目录资源使用情况的任务，API请求路径的feature取值为dir-usage，以下简称为DU任务。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks`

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
    required    string    path    文件系统id
  --limit
    optional    integer    query    limit, 取值为正整数. 默认为20，最大值为100
  --marker
    optional    string    query    marker填写为上一页返回的最后一条记录的task_id，作为下一次分页的起始值。比如，marker为d651ea2b-2b20-4c6d-8bbf-2adcec18dac9，limit为100，表示从d651ea2b-2b20-4c6d-8bbf-2adcec18dac9后返回最多100条满足查询条件的记录。
```

## 请求示例

1. 执行 `hcloud SFSTurbo ListFsTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo ListFsTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "feature": "value",
    "project_id": "value",
    "share_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud SFSTurbo ListFsTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务ID
  tasks.[N].status
    string    任务状态, SUCCESS表示成功，DOING表示正在执行，FAIL表示失败
  tasks.[N].dir_usage.path
    string    文件系统内合法的目录全路径
  tasks.[N].dir_usage.used_capacity
    integer    占用容量，单位：byte
  tasks.[N].dir_usage.file_count.dir
    integer    目录数目
  tasks.[N].dir_usage.file_count.regular
    integer    普通文件数目
  tasks.[N].dir_usage.file_count.pipe
    integer    管道文件数目
  tasks.[N].dir_usage.file_count.char
    integer    字符设备数目
  tasks.[N].dir_usage.file_count.block
    integer    块设备数目
  tasks.[N].dir_usage.file_count.socket
    integer    套接字数目
  tasks.[N].dir_usage.file_count.symlink
    integer    符号链接数目
  tasks.[N].dir_usage.message
    string    错误信息
  tasks.[N].begin_time
    string    任务开始时间，UTC时间，例如：2006-01-02 15:04:05'
  tasks.[N].end_time
    string    任务结束时间，UTC时间，例如：2006-01-02 15:04:06'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "begin_time": "2023-03-01 11:46:01",
      "dir_usage": {
        "file_count": {
          "block": 0,
          "char": 0,
          "dir": 0,
          "pipe": 0,
          "regular": 0,
          "socket": 0,
          "symlink": 0
        },
        "message": "",
        "path": "/path",
        "used_capacity": 0
      },
      "end_time": "2023-03-01 11:46:01",
      "status": "SUCCESS",
      "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
    }
  ]
}
```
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
