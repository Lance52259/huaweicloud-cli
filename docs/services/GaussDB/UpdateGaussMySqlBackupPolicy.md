# UpdateGaussMySqlBackupPolicy

设置自动备份策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --backup_policy.keep_days
    required    integer    body    备份文件的保留天数。
  --backup_policy.period
    required    string    body    备份周期配置。自动备份将在每星期指定的天进行。
    
    取值范围：格式为逗号隔开的数字，数字代表星期。
    
    取值示例：1,2,3,4则表示备份周期配置为星期一、星期二、星期三和星期四。
  --backup_policy.start_time
    required    string    body    备份时间段。自动备份将在该时间段内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。HH取值必须比hh大1。mm和MM取值必须相同，且取值必须为00。
    
    取值示例：21:00-22:00
  --backup_policy.retention_num_backup_level1
    optional    integer    body    一级备份保留数量，默认值为0。当一级备份开关开启时，该参数值有效。取值：0或1
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB UpdateGaussMySqlBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateGaussMySqlBackupPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_policy": {
      "keep_days": 1,
      "period": "value",
      "retention_num_backup_level1": 1,
      "start_time": "value"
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
hcloud GaussDB UpdateGaussMySqlBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "ef25188419f941309882d2986b2210b9in07",
  "instance_name": "gauss-mysql",
  "status": "COMPLETED"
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
