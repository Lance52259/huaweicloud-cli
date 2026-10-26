# ListFullSqlExportTasks

获取全量SQL导出任务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/get-export-task-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    query    实例ID
  --page_no
    required    integer    query    页码
  --page_size
    required    integer    query    每页记录数
  --task_id
    optional    integer    query    任务ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListFullSqlExportTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListFullSqlExportTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "page_no": 1,
    "page_size": 1,
    "task_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListFullSqlExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    导出任务总数
  task_list.[N].task_id
    integer    任务ID
  task_list.[N].instance_id
    string    实例ID
  task_list.[N].task_status
    integer    任务状态。取值范围：0（等待）、1（运行中）、2（失败）、3（成功）、4（超时）、5（OBS文件已删除）
  task_list.[N].start_time
    integer    导出任务开始时间
  task_list.[N].end_time
    integer    导出任务结束时间
  task_list.[N].last_record_time
    integer    最后一条SQL执行的时间点
  task_list.[N].create_at
    integer    导出任务创建时间
  task_list.[N].export_line_num
    integer    导出行数
  task_list.[N].download_url
    string    导出文件下载URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
