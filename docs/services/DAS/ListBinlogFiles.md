# ListBinlogFiles

查询binlog文件列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/list-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListBinlogFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListBinlogFiles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binlog_type": "latest",
    "cur_page": 1,
    "end_time": 1641081599000,
    "per_page": 10,
    "start_time": 1640995200000
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListBinlogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
