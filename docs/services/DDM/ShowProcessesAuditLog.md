# ShowProcessesAuditLog

查询kill会话审计日志

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/processes-audit-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID或关联RDS的ID。
  --end_time
    required    string    query    结束时间，UTC time，精确到毫秒。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。结束时间与开始时间，间隔不能超过7天。
  --start_time
    required    string    query    开始时间，UTC time，精确到毫秒。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~128。不传该参数时，默认值为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ShowProcessesAuditLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowProcessesAuditLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud DDM ShowProcessesAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  process_audit_logs.[N].instance_id
    string    实例id
  process_audit_logs.[N].instance_name
    string    实例名
  process_audit_logs.[N].process_id
    string    会话id
  process_audit_logs.[N].execute_user_name
    string    执行用户名
  process_audit_logs.[N].execute_time
    string    发生时间，UTC时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "process_audit_logs": [
    {
      "execute_time": "2024-06-18T03:08:15+0800",
      "execute_user_name": "user_name",
      "instance_id": "5af0884170a84164980f79f9f5bf230cin09",
      "instance_name": "UTS-ddm-name",
      "process_id": 6708736
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
