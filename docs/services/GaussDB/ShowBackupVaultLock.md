# ShowBackupVaultLock

查询备份合规锁配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/vault-lock`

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
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowBackupVaultLock --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_vaultlock_info.lock_retention_days
    integer    **参数解释**：
    
    合规锁保留期，单位是天。
    
    **取值范围**：
    
    1-36500。
  backup_vaultlock_info.lock_policy
    boolean    **参数解释**：
    
    合规锁配置策略。
    
    **取值范围**：
    
    - true：已开启合规锁配置。
    - false: 未开启合规锁配置。
  backup_vaultlock_info.lock_start_time
    integer    **参数解释**：
    
    合规锁开始时间，时间戳格式。
    
    **取值范围**：
    
    不涉及。
  backup_vaultlock_info.lock_end_time
    integer    **参数解释**：
    
    合规锁结束时间，时间戳格式。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_vaultlock_info": {
    "lock_end_time": 1773647569000,
    "lock_policy": true,
    "lock_retention_days": 7,
    "lock_start_time": 1773042769955
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
