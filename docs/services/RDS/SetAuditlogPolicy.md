# SetAuditlogPolicy

设置审计日志策略。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SetAuditlogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetAuditlogPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
