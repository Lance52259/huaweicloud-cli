# ListBinlogExports

导出binlog任务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/export-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --cur_page
    optional    integer    query    当前页码
  --per_page
    optional    integer    query    每页数量
```

## 请求示例

```bash
hcloud DAS ListBinlogExports --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  task_list.[N].task_id
    integer    任务ID
  task_list.[N].instance_id
    string    实例ID
  task_list.[N].task_status
    integer    任务状态。取值范围：0（初始化）、1（运行中）、2（部分成功）、3（成功）、4（失败）、-1（已删除）
  task_list.[N].start_time
    integer    开始时间
  task_list.[N].end_time
    integer    结束时间
  task_list.[N].last_record_time
    integer    最后记录时间
  task_list.[N].create_at
    integer    任务创建时间
  task_list.[N].export_line_num
    integer    导出行数
  task_list.[N].download_url
    string    文件下载地址
  task_list.[N].source_file_name
    string    binlog源文件名
  task_list.[N].parse_task_id
    integer    解析任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
