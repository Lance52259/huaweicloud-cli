# SetAuditlogPolicy

设置审计日志策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --keep_days
    required    integer    body    审计日志保存天数，取值范围0，7~732。
    - 取值0，表示关闭审计日志策略。
    - 取值7~732，表示开启审计日志策略，并设置审计日志保存天数为该值。
  --audit_scope
    optional    string    body    仅打开审计日志策略时有效，并且为空时，默认全部。审计范围。请输入数据库或集合名称，多个库或集合请用英文逗号分隔。若名称中有英文逗号，请在逗号前添加“$”符号，用以区分分隔符。
  --audit_types.[N]
    optional    array<string>    body    仅打开审计日志策略时有效，并且为空时，默认全部。审计类型。支持insert，delete，update，query等。
  --reserve_auditlogs
    optional    string    body    仅关闭审计日志策略时有效。
    - true（默认），表示关闭审计日志策略的同时，保留历史审计日志。
    - false，表示关闭审计日志策略的同时，删除已有的历史审计日志。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDS SetAuditlogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS SetAuditlogPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "audit_scope": "string",
    "audit_types": [
      {}
    ],
    "keep_days": 0,
    "reserve_auditlogs": "string"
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
hcloud DDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
