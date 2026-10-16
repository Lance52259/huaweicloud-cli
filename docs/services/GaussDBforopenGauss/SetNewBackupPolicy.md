# SetNewBackupPolicy

设置自动备份策略

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/instances/{{instance_id}}/backups/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --backup_policy.differential_period
    required    string    body    **参数解释**:
    差异备份间隔时间配置。每次自动差异备份的间隔时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    格式为逗号隔开的数字，数字代表星期，取1~7。
    取值示例：
    15、30、60、180、360、720、1440。单位：分钟。
    **默认取值**:
    不涉及。
  --backup_policy.keep_days
    required    integer    body    **参数解释**:
    备份文件可以保存的天数。
    **约束限制**:
    不涉及。
    **取值范围**:
    1-732天。如果需要延长保留时间请联系客服人员申请，自动备份最长可以保留36500天。
    **默认取值**:
    不涉及。
  --backup_policy.period
    required    string    body    **参数解释**:
    全量备份周期配置。自动全量备份将在每周对应的UTC日期进行。
    **约束限制**:
    - 该时间段为执行备份的UTC日期。比如备份时间为当地时间周一、周二05:00-06:00，时区为UTC+08:00，则period传入1,7；如果时区为UTC+04:00，period传入1,2。
    - 当填写period时，建议同时填写start_time，再下发修改，以免修改后的备份时间段和周期在您的时区不符合预期。
    
    **取值范围**:
    格式为逗号隔开的数字，数字代表星期，取1~7。
    取值示例：
    - 1,2,3,4 表示备份周期配置为星期一、星期二、星期三和星期四。
    - 1,2,3,4,5,6,7 则表示星期一至星期日每天执行一次自动备份。
    - 1,3,5表示周一、周三、周五执行一次自动备份。
    
    **默认取值**:
    不涉及。
  --backup_policy.start_time
    required    string    body    **参数解释**:
    备份时间段。自动备份将在该时间段内触发。
    **约束限制**:
    - 该时间段为执行备份的UTC时间段。比如备份时间是当地时间05:00-06:00，时区为UTC+08:00，则接口需要传入21:00-22:00；如果时区为UTC+04:00，接口传入01:00-02:00。
    - 当填写start_time时，建议同时填写period，再下发修改，以免修改后的备份时间段和周期在您的时区不符合预期。
    
    **取值范围**:
    非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    HH取值必须比hh大1，mm和MM取值必须相同，且取值必须为00。
    取值示例：
    21:00-22:00
    **默认取值**:
    不涉及。
  --backup_policy.enable_standby_backup
    optional    boolean    body    **参数解释**:
    是否启用备机备份。
    **约束限制**:
    不支持单节点实例及V2.0-3.100.0以下的实例。
    **取值范围**:
    - true：启用备机备份。
    - false：不启用备机备份。
    
    **默认取值**:
    不涉及。
  --backup_policy.file_split_size
    optional    integer    body    **参数解释**:
    文件拆分大小。全量、差量备份时产生的备份文件会根据该参数的值进行拆分。
    **约束限制**:
    需为4的倍数。
    **取值范围**:
    可设置范围为0~1024GB。0GB表示不限制大小。
    **默认取值**:
    4GB
  --backup_policy.prefetch_block
    optional    integer    body    **参数解释**:
    差量预取页面个数。控制差量备份时读取磁盘上表文件差量修改页面的预取页面个数。当差量修改页面非常集中时（如数据导入场景），可以适当调大该值；当差量修改页面非常分散时（如随机更新），可以适当调小该值。
    **约束限制**:
    不涉及。
    **取值范围**:
    1~8192
    **默认取值**:
    64
  --backup_policy.rate_limit
    optional    integer    body    **参数解释**:
    备份限速。控制备份时备份数据上传OBS的速度，限速用于限制上传备份对上传带宽的影响。
    **约束限制**:
    不涉及。
    **取值范围**:
    0~1024MB/s，0表示不限速。
    **默认取值**:
    75MB/s
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss SetNewBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss SetNewBackupPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_policy": {
      "differential_period": "value",
      "enable_standby_backup": true,
      "file_split_size": 1,
      "keep_days": 1,
      "period": "value",
      "prefetch_block": 1,
      "rate_limit": 1,
      "start_time": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss SetNewBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
