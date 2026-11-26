# ModifyBackupVaultLock

打开或延期备份合规锁配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/vault-lock`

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
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --action
    required    string    body    **参数解释**：
    
    操作类型。
    
    **约束限制**：
    
    当前只支持开启和延期。不区分大小写。
    
    **取值范围**：
    - enable：开启。
    - extend：延期。
    
    **默认取值**：
    
    enable。
  --backup_vaultlock_info.lock_policy
    required    boolean    body    **参数解释**：
    
    合规锁配置策略。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    当前仅支持设置为true，表示开启或延期合规锁。
    
    **默认取值**：
    
    true。
  --backup_vaultlock_info.lock_retention_days
    required    integer    body    **参数解释**：
    
    合规锁保留期，单位是天。
    
    **约束限制**：
    
    仅支持按天配置。
    
    **取值范围**：
    
    1-36500。
    
    **默认取值**：
    
    1。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ModifyBackupVaultLock --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyBackupVaultLock --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "backup_vaultlock_info": {
      "lock_policy": true,
      "lock_retention_days": 1
    }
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
hcloud GaussDB ModifyBackupVaultLock --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
