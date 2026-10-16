# ShowBinlogTaskInfo

查看binlog解析任务详情

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/get-task-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --task_id
    required    integer    query    任务ID
```

## 请求示例

```bash
hcloud DAS ShowBinlogTaskInfo --cli-profile=profileName --project_id=value --connection_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    解析任务ID
  gmt_create
    integer    任务创建时间，单位毫秒
  gmt_modified
    integer    任务修改时间，单位毫秒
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
  position
    string    binlog文件解析位置
  status
    integer    任务状态。取值范围：0（初始化）、1（运行中）、2（部分成功）、3（成功）、4（失败）、-1（已删除）
  err_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
