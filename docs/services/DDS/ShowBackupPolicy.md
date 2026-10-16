# ShowBackupPolicy

查询自动备份策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
```

## 请求示例

```bash
hcloud DDS ShowBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_policy.keep_days
    integer    备份文件可以保存的天数。
  backup_policy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
  backup_policy.period
    string    备份周期配置。自动备份将在每星期指定的天进行。
  backup_policy.enable_incremental_backup
    boolean    是否开启增量备份。true：表示增量备份策略为开启状态；false：表示增量备份策略为关闭状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_policy": {
    "enable_incremental_backup": true,
    "keep_days": 7,
    "period": "1,2,4,5,6",
    "start_time": "19:00-20:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
