# SetAuditlogPolicy

设置审计日志策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DDS SetAuditlogPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS SetAuditlogPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audit_scope": "value",
    "audit_types": [
      {}
    ],
    "keep_days": 1,
    "reserve_auditlogs": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
