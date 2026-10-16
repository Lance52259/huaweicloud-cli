# ShowBackupUsageExceededInstances

查询当前项目和账号下备份空间使用量超过告警阈值的实例列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups/usage-alarm/exceeded-instances`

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
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0及以上。
    
    **默认取值**：
    
    0。
```

## 请求示例

```bash
hcloud RDS ShowBackupUsageExceededInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "instance_id": "3b2f4a5e-6b7c-8d9e-0f1a-2b3c4d5e6f7a",
      "obs_free_backup_space_gb": 40,
      "obs_usage_gb": 80.5,
      "snapshot_free_backup_space_gb": 40,
      "snapshot_usage_gb": 45.3
    }
  ],
  "total": 1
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
