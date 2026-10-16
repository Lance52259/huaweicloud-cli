# UpdateBackupUsageAlarmConfig

修改备份空间告警配置，包括告警开关、阈值百分比和增量百分比。关闭告警时不需要传阈值和增量参数。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/backups/usage-alarm-config`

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
  --alarm_enabled
    required    string    body    **参数解释**：
    
    告警开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ON
    - OFF
    
    **默认取值**：
    
    不涉及。
  --increment_percent
    optional    integer    body    **参数解释**：
    
    增量百分比，占免费备份空间大小的百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    10
  --threshold_percent
    optional    integer    body    **参数解释**：
    
    阈值百分比，占免费备份空间大小的百分比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    90
```

## 请求示例

1. 执行 `hcloud RDS UpdateBackupUsageAlarmConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_enabled": "value",
    "increment_percent": 1,
    "threshold_percent": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
