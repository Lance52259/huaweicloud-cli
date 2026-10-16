# ListBigkeyScanTasks

查询大key分析任务列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/bigkey-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --status
    optional    string    query    分析任务状态
```

## 请求示例

1. 执行 `hcloud DCS ListBigkeyScanTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListBigkeyScanTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DCS ListBigkeyScanTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  count
    integer    总数
  records.[N].id
    string    大key分析记录ID
  records.[N].status
    string    分析任务状态
  records.[N].scan_type
    string    分析方式
  records.[N].created_at
    string    分析任务创建时间,格式为："2020-06-15T02:21:18.669Z"
  records.[N].started_at
    string    分析任务开始时间,格式为："2020-06-15T02:21:18.669Z"
  records.[N].finished_at
    string    分析任务结束时间,格式为："2020-06-15T02:21:18.669Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "records": [
    {
      "created_at": "2020-06-15T02:21:18.669Z",
      "finished_at": "2020-06-15T02:21:25.588Z",
      "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
      "scan_type": "manual",
      "started_at": "2020-06-15T02:21:23.534Z",
      "status": "success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4919",
  "error_msg": "Does not support bigkey analyze."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
