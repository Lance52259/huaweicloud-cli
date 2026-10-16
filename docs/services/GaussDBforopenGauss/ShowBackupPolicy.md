# ShowBackupPolicy

查询自动备份策略。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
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
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_policy.keep_days
    integer    全量备份文件可以保存的天数。
  backup_policy.start_time
    string    全量备份时间段。自动备份将在该时间段内触发。除关闭自动备份策略外，必选。
    
    取值范围：格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    - HH取值必须比hh大1。
    - mm和MM取值必须相同，且取值必须为00。
  backup_policy.period
    string    全量备份周期配置。自动备份将在每星期指定的天进行。
    
    取值范围：格式为逗号隔开的数字，数字代表星期。
  backup_policy.differential_priod
    string    差量备份周期配置。自动差量备份将每隔周期分钟执行(废弃)。
  backup_policy.differential_period
    integer    差量备份周期配置。自动差量备份将每隔周期分钟执行。
  backup_policy.rate_limit
    integer    备份时备份数据上传OBS的速度，单位为MB/s。范围为0~1024MB/s，默认75MB/s，0MB/s表示不限速。
  backup_policy.prefetch_block
    integer    控制差量备份时读取磁盘上表文件差量修改页面的预取页面个数，可设置范围为1~8192，默认64。
  backup_policy.filesplit_size
    integer    废弃。
  backup_policy.file_split_size
    integer    全量、差量备份时产生的备份文件会根据分片大小进行拆分，可设置范围为0~1024GB，设置需为4的倍数，默认4GB，0GB表示不限制大小。
    
    取值范围：0 ~ 1024
  backup_policy.enable_standby_backup
    boolean    是否启用备机备份。
    
    取值范围：true|false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_policy": {
    "differential_period": 30,
    "enable_standby_backup": false,
    "file_split_size": 4,
    "keep_days": 7,
    "period": "1,2",
    "prefetch_block": 64,
    "rate_limit": 75,
    "start_time": "19:00-20:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
