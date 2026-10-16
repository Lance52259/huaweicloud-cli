# SetAuditLogPolicy

设置审计日志策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/audit-log-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --keep_days
    required    integer    body    **参数解释**：
    
    审计日志保存天数，0表示关闭审计日志策略。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0~732。
    
    **默认取值**：
    
    7。
  --audit_types.[N]
    optional    array<string>    body    **参数解释**：
    
    审计记录的操作类型，动态范围。空表示不过滤任何操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --reserve_audit_logs
    optional    boolean    body    **参数解释**：
    
    仅关闭审计日志策略时有效。
    - true（默认），表示关闭审计日志策略的同时，保留历史审计日志。
    - false，表示关闭审计日志策略的同时，删除已有的历史审计日志。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    true|false。
    
    **默认取值**：
    
    true。
```

## 请求示例

1. 执行 `hcloud GaussDB SetAuditLogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetAuditLogPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audit_types": [
      {}
    ],
    "keep_days": 1,
    "reserve_audit_logs": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetAuditLogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释**：
    
    设置审计日志策略的操作结果。
    
    **取值范围**：
    
    COMPLETED|FAILED。
  job_id
    string    **参数解释**：
    
    任务流id。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94",
  "result": "COMPLETED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
