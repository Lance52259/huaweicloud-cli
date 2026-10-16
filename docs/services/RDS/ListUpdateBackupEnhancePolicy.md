# ListUpdateBackupEnhancePolicy

查询高级备份策略，可查看自定义稀疏备份等

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/enhance-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --time_zone
    optional    string    query    用户当前时区，例：plus08
```

## 请求示例

```bash
hcloud RDS ListUpdateBackupEnhancePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  begin_time
    string    备份时间段开始时间
  end_time
    string    备份时间段结束时间
  frequency
    string    高频备份的频率
  manual_backup_retention_days
    string    手动备份保留时长
  policies
    array    备份策略集
  policies.period
    string    备份周期的crontab表达式
  policies.retention_days
    integer    保留时长（天）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "17:00:00",
  "end_time": "18:00:00",
  "frequency": 60,
  "manual_backup_retention_days": "string",
  "policies": [
    {
      "period": "* * 1,2,3,4,5,6,7",
      "retention_days": 7
    }
  ]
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
