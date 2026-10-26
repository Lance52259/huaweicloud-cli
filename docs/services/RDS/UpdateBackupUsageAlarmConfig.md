# UpdateBackupUsageAlarmConfig

修改备份空间告警配置，包括告警开关、阈值百分比和增量百分比。关闭告警时不需要传阈值和增量参数。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/backups/usage-alarm-config`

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

1. **获取操作参数JSON骨架**

执行 `hcloud RDS UpdateBackupUsageAlarmConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
