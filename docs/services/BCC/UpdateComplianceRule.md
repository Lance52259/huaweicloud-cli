# UpdateComplianceRule

更新自定义合规规则

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/backup/compliancerules/{{compliance_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --compliance_id
    required    string    path    合规id
  --domain_id
    required    string    path    账号ID
  --local_backup_enabled
    required    boolean    body    是否启用本地备份
  --description
    optional    string    body    规则描述
  --is_cross_account_backup_forced
    optional    boolean    body    是否强制开启跨账号备份
  --local_backup_frequency.days_of_week.[N]
    optional    array<string>    body    如果type是weekly必选，表示一周内那些天备份 如：["MO", "TU", "WE", "TH", "FR", "SA", "SU"]
  --local_backup_frequency.interval
    optional    integer    body    daily类型下，间隔多少天，默认值：1
  --local_backup_frequency.times_per_day
    optional    integer    body    每日执行次数
  --local_backup_frequency.type
    optional    string    body    备份频率类型，可选daily weekly
  --local_backup_retention
    optional    integer    body    本地备份副本保留时长
  --local_worm_enabled
    optional    boolean    body    本地副本是否启用WORM特性。
  --remote_backup_enabled
    optional    boolean    body    是否启用异地复制
  --remote_backup_retention
    optional    integer    body    异地复制副本保留时长。
  --remote_worm_enabled
    optional    boolean    body    异地复制副本是否开启WORM特性
```

## 请求示例

1. 执行 `hcloud BCC UpdateComplianceRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC UpdateComplianceRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "is_cross_account_backup_forced": true,
    "local_backup_enabled": true,
    "local_backup_frequency": {
      "days_of_week": [
        {}
      ],
      "interval": 1,
      "times_per_day": 1,
      "type": "value"
    },
    "local_backup_retention": 1,
    "local_worm_enabled": true,
    "remote_backup_enabled": true,
    "remote_backup_retention": 1,
    "remote_worm_enabled": true
  },
  "path": {
    "compliance_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud BCC UpdateComplianceRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  compliance_id
    string    合规id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_id": "6819c338354e8e10aa67f67a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
