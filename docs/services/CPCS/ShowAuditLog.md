# ShowAuditLog

查询平台审计日志

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/platform/audit-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    integer    query    结束时间
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --start_time
    optional    integer    query    开始时间
```

## 请求示例

1. 执行 `hcloud CPCS ShowAuditLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowAuditLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud CPCS ShowAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    日志总数
  audit_records.[N].id
    string    日志ID
  audit_records.[N].tenant_id
    string    租户ID
  audit_records.[N].cluster_id
    string    集群ID
  audit_records.[N].cluster_type
    string    集群类型
  audit_records.[N].operation
    string    操作
  audit_records.[N].time
    integer    时间
  audit_records.[N].status
    string    操作状态
  audit_records.[N].failure_message
    string    操作失败消息
  audit_records.[N].verification
    string    操作验证信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_records": [
    {
      "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "cluster_type": "ENCRYPT_DECRYPT",
      "failure_message": "failure",
      "id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "operation": "create",
      "status": "ok",
      "tenant_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "time": 1702181694618,
      "verification": "ok"
    }
  ],
  "total": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
