# CreateSlowLogExportTaskNew

创建慢日志导出任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/create-slow-log-export-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --bucket_name
    required    string    body    OBS桶名
  --end_time
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_time
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --client
    optional    string    body    客户端
  --execute_time_max
    optional    integer    body    最大执行时间（Unix timestamp），单位：毫秒
  --execute_time_min
    optional    integer    body    最小执行时间（Unix timestamp），单位：毫秒
  --export_type
    optional    string    body    导出类型
  --file_path
    optional    string    body    文件目录
  --fuzzy_sql
    optional    string    body    模糊SQL
  --killed
    optional    string    body    执行状态
  --max_avg_execute_time
    optional    number    body    最大平均执行时间
  --min_avg_execute_time
    optional    number    body    最小平均执行时间
  --operation
    optional    string    body    操作（可组合，用逗号分隔）
  --rows_max_examined
    optional    integer    body    最大扫描行数
  --rows_min_examined
    optional    integer    body    最小扫描行数
  --sort_asc
    optional    boolean    body    排序顺序（true：正序，false：逆序）
  --sort_field
    optional    string    body    排序字段
  --time_zone
    optional    string    body    时区
  --user
    optional    string    body    用户
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS CreateSlowLogExportTaskNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateSlowLogExportTaskNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "my-bucket",
    "client": "192.168.1.1",
    "end_time": 1641081599000,
    "execute_time_max": 5000,
    "execute_time_min": 1000,
    "export_type": "slowsqldetails",
    "file_path": "/slow-logs",
    "fuzzy_sql": "SELECT * FROM users WHERE",
    "killed": "completed",
    "max_avg_execute_time": 1000.5,
    "min_avg_execute_time": 100.5,
    "operation": "SELECT,UPDATE",
    "rows_max_examined": 10000,
    "rows_min_examined": 100,
    "sort_asc": false,
    "sort_field": "execute_time",
    "start_time": 1640995200000,
    "time_zone": "Asia/Shanghai",
    "user": "root"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS CreateSlowLogExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": 3397
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
