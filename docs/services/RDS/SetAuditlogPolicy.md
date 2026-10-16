# SetAuditlogPolicy

设置审计日志策略。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --keep_days
    required    integer    body    审计日志保存天数，取值范围0~3660。0表示关闭审计日志策略。
  --audit_types.[N]
    optional    array<string>    body    审计记录的操作类型，动态范围。空表示不过滤任何操作类型。该参数仅针对RDS for MySQL实例。
  --databases.[N]
    optional    array<string>    body    仅打开审计日志策略时有效。内容为打开审计日志时需自动安装pg_audit插件的数据库名称。空表示不自动安装。该参数仅针对RDS for PostgreSQL实例。
  --reserve_auditlogs
    optional    boolean    body    仅关闭审计日志策略时有效。
    
    - true（默认），表示关闭审计日志策略的同时，延迟删除已有的历史审计日志。
    - false，表示关闭审计日志策略的同时，删除已有的历史审计日志。
```

## 请求示例

1. 执行 `hcloud RDS SetAuditlogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetAuditlogPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audit_types": [
      {}
    ],
    "databases": [
      {}
    ],
    "keep_days": 1,
    "reserve_auditlogs": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "COMPLETED"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
