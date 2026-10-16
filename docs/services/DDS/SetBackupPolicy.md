# SetBackupPolicy

设置自动备份策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --backup_policy.enable_incremental_backup
    optional    boolean    body    增量备份开关。不传这个参数则不对增备状态进行改动。开启增量备份后，系统会自动进行增量备份。增量备份开关的取值和约束如下：
    - false，代表关闭增量备份，关闭会将之前做的增量备份清理。
    - true，代表开启增量备份，开启增量备份会触发一次全量备份。
  --backup_policy.keep_days
    optional    string    body    指定已生成的备份文件可以保存的天数。
    取值范围：0～732。取0值，表示关闭自动备份策略。
  --backup_policy.period
    optional    string    body    备份周期配置。自动备份将在每星期指定的天进行。取值范围：格式为半角逗号隔开的数字，数字代表星期。保留天数取值不同，备份周期约束如下：
    - 0天，不传该参数。
    - 1～6天，备份周期全选，取值为：1,2,3,4,5,6,7。
    - 7～732天，备份周期至少选择一周中的一天。示例：1,2,3,4。
  --backup_policy.start_time
    optional    string    body    备份时间段。自动备份将在该时间段内触发。开启自动备份策略时，该参数必选；关闭自动备份策略时，不传该参数。
    取值范围：格式必须为hh:mm-HH:MM，且有效，当前时间指UTC时间。
    - HH取值必须比hh大1。
    - mm和MM取值必须相同，且取值必须为00、15、30或45。
    取值示例：
    - 08:15-09:15
    - 23:00-00:00
```

## 请求示例

1. 执行 `hcloud DDS SetBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS SetBackupPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_policy": {
      "enable_incremental_backup": true,
      "keep_days": "value",
      "period": "value",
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
hcloud DDS SetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
