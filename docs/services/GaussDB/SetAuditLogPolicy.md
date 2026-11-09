# SetAuditLogPolicy

设置审计日志策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/audit-log-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB SetAuditLogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SetAuditLogPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "audit_types": [
      {}
    ],
    "keep_days": 0,
    "reserve_audit_logs": true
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
hcloud GaussDB SetAuditLogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
