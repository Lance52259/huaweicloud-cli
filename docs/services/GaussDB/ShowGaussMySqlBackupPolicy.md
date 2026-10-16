# ShowGaussMySqlBackupPolicy

查询自动备份策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ShowGaussMySqlBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_policy.keep_days
    integer    指定已生成的备份文件可以保存的天数。取值范围：1～732。
  backup_policy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    取值范围：格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
  backup_policy.period
    string    备份周期配置。自动备份将在每星期指定的天进行。
    取值范围：格式为逗号隔开的数字，数字代表星期。
  backup_policy.retention_num_backup_level1
    integer    一级备份保留数量。当一级备份开关开启时，返回此参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_policy": {
    "keep_days": "7,",
    "period": "1,2",
    "retention_num_backup_level1": 1,
    "start_time": "19:00-20:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
