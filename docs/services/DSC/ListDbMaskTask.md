# ListDbMaskTask

查询脱敏任务执行列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/server/mask/dbs/templates/{{template_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    模板ID
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
  --workspace_id
    optional    string    query    工作区ID
```

## 请求示例

1. 执行 `hcloud DSC ListDbMaskTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ListDbMaskTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "workspace_id": "value"
  }
}
```

```bash
hcloud DSC ListDbMaskTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].db_type
    string    DB类型
  tasks.[N].end_time
    integer    任务结束时间
  tasks.[N].execute_line
    integer    执行行数
  tasks.[N].id
    string    任务ID
  tasks.[N].progress
    integer    执行进度
  tasks.[N].run_status
    string    任务运行状态
  tasks.[N].start_time
    integer    任务开始时间
  tasks.[N].task_template_id
    string    任务模板ID
  tasks.[N].type
    string    任务类型
  total
    integer    脱敏任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "db_type": "MySQL",
      "end_time": 1658717568622,
      "execute_line": 100000,
      "id": "xxxxxxxxxxxx",
      "progress": 100,
      "run_status": "FINISHED",
      "start_time": 1658717544469,
      "task_template_id": "xxxxxxxxxxxx",
      "type": "MANUAL"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
