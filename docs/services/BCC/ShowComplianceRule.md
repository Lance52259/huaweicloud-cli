# ShowComplianceRule

查看自定义合规规则详情

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/compliancerules/{{compliance_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --compliance_id
    required    string    path    合规Id
  --domain_id
    required    string    path    账号ID
```

## 请求示例

```bash
hcloud BCC ShowComplianceRule --cli-profile=profileName --compliance_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  is_system_embedded
    boolean    是否系统内置规则
  domain_id
    string    账号ID
  resource_type
    string    资源类型
  backup_type
    string    备份类型
  local_backup_enabled
    boolean    是否启用本地备份
  local_backup_retention
    integer    本地备份副本保留时长
  local_backup_frequency.type
    string    备份频率类型，可选daily weekly
  local_backup_frequency.times_per_day
    integer    每日执行次数
  local_backup_frequency.interval
    integer    daily类型下，间隔多少天，默认值：1
  local_backup_frequency.days_of_week.[N]
    array<string>    如果type是weekly必选，表示一周内那些天备份 如：["MO", "TU", "WE", "TH", "FR", "SA", "SU"]
  remote_backup_enabled
    boolean    是否启用异地复制。
  remote_backup_retention
    integer    异地复制副本保留时长。
  local_worm_enabled
    boolean    本地副本是否启用WORM特性。
  remote_worm_enabled
    boolean    异地复制副本是否启用WORM特性。
  is_cross_account_backup_forced
    boolean    是否开启强制跨账号备份
  description
    string    规则描述
  created
    integer    规则创建时间
  updated
    integer    规则更新时间
  name
    string    合规规则名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_type": "full_backup",
  "description": "in ut adipisicing exercitation",
  "domain_id": "06dde4de1800d3f50f52c002xxxxxxxx",
  "id": "6819c338354e8e10aa67f67a",
  "is_cross_account_backup_forced": true,
  "is_system_embedded": false,
  "local_backup_enabled": true,
  "local_backup_frequency": {
    "days_of_week": [
      "MO",
      "TU",
      "WE",
      "TH",
      "FR",
      "SA",
      "SU"
    ],
    "times_per_day": 1,
    "type": "weekly"
  },
  "local_backup_retention": 11,
  "local_worm_enabled": false,
  "remote_backup_enabled": true,
  "remote_backup_retention": 1,
  "remote_worm_enabled": true,
  "resource_type": "cloudservers"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
