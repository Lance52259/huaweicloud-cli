# CreateBinlogTask

创建binlog解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/create-task`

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
    required    string    body    binlog类型。取值范围：latest（最近日志）、backup（归档日志）、fragment（碎片备份日志）
  --file_name
    required    string    body    binlog文件名称
  --backup_id
    optional    string    body    归档ID
```

## 请求示例

1. 执行 `hcloud DAS CreateBinlogTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateBinlogTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_id": "value",
    "binlog_type": "value",
    "file_name": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateBinlogTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    任务ID
  gmt_create
    integer    任务创建时间，单位：毫秒
  gmt_modified
    integer    任务修改时间，单位：毫秒
  tenant_id
    string    租户ID
  tenant_name
    string    租户名称
  user_id
    string    用户ID
  user_name
    string    用户名称
  connection_id
    string    连接ID
  binlog_type
    string    binlog类型。取值范围：latest（最近日志）、backup（归档日志）
  file_name
    string    binlog文件名称
  backup_id
    string    备份文件ID
  status
    integer    任务状态。取值范围：0（初始化）、1（运行中）、2（部分成功）、3（成功）、4（失败）、-1（已删除）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
