# ListBinlogFiles

查询binlog文件列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/list-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --binlog_type
    required    string    body    binlog类型
  --cur_page
    optional    integer    body    当前页
  --end_time
    optional    integer    body    结束时间
  --per_page
    optional    integer    body    分页大小
  --start_time
    optional    integer    body    开始时间
```

## 请求示例

1. 执行 `hcloud DAS ListBinlogFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListBinlogFiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "binlog_type": "value",
    "cur_page": 1,
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListBinlogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  file_list.[N].file_name
    string    文件名称
  file_list.[N].backup_id
    string    备份ID
  file_list.[N].file_size
    integer    文件大小
  file_list.[N].task_info.id
    integer    任务ID
  file_list.[N].task_info.gmt_create
    integer    任务创建时间，单位：毫秒
  file_list.[N].task_info.gmt_modified
    integer    任务修改时间，单位：毫秒
  file_list.[N].task_info.tenant_id
    string    租户ID
  file_list.[N].task_info.tenant_name
    string    租户名称
  file_list.[N].task_info.user_id
    string    用户ID
  file_list.[N].task_info.user_name
    string    用户名称
  file_list.[N].task_info.connection_id
    string    连接ID
  file_list.[N].task_info.binlog_type
    string    binlog类型。取值范围：latest（最近日志）、backup（归档日志）
  file_list.[N].task_info.file_name
    string    binlog文件名称
  file_list.[N].task_info.backup_id
    string    备份文件ID
  file_list.[N].task_info.status
    integer    任务状态。取值范围：0（初始化）、1（运行中）、2（部分成功）、3（成功）、4（失败）、-1（已删除）
  file_list.[N].task_info.err_msg
    string    错误信息
  file_list.[N].begin_time
    string    binlog备份开始时间
  file_list.[N].end_time
    string    binlog备份结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
