# BindResourceLevelCompliance

资源分级绑定合规规则，会导致属于改等级的资源的合规结果发生变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resource-levels/{{level_id}}/compliance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账户ID
  --level_id
    required    string    path    资源等级ID
  --compliance_id
    required    string    body    合规规则id
```

## 请求示例

```bash
hcloud BCC BindResourceLevelCompliance --cli-profile=profileName --domain_id=value --level_id=value --compliance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资源分级ID
  resource_level_name
    string    资源分级名称
  providers.[N]
    array<string>    资源类型
  resource_level
    integer    资产级别，支持五级 。1公开，2一般，3关键，4重要，5核心
  description
    string    描述
  domain_id
    string    账户ID
  organization_id
    string    组织ID
  project_id
    string    企业项目ID
  apply_type
    integer    应用方式。1：按标签匹配；2：按照资源类型和资源名称正则匹配；3：按照资源ID
  apply_rule
    string    应用的规则
  compliance_rule.id
    string    id
  compliance_rule.is_system_embedded
    boolean    是否系统内置规则
  compliance_rule.domain_id
    string    账号ID
  compliance_rule.resource_type
    string    资源类型
  compliance_rule.backup_type
    string    备份类型
  compliance_rule.local_backup_enabled
    boolean    是否启用本地备份
  compliance_rule.local_backup_retention
    integer    本地备份副本保留时长
  compliance_rule.local_backup_frequency.type
    string    备份频率类型，可选daily weekly
  compliance_rule.local_backup_frequency.times_per_day
    integer    每日执行次数
  compliance_rule.local_backup_frequency.interval
    integer    daily类型下，间隔多少天，默认值：1
  compliance_rule.local_backup_frequency.days_of_week.[N]
    array<string>    如果type是weekly必选，表示一周内那些天备份 如：["MO", "TU", "WE", "TH", "FR", "SA", "SU"]
  compliance_rule.remote_backup_enabled
    boolean    是否启用异地复制。
  compliance_rule.remote_backup_retention
    integer    异地复制副本保留时长。
  compliance_rule.local_worm_enabled
    boolean    本地副本是否启用WORM特性。
  compliance_rule.remote_worm_enabled
    boolean    异地复制副本是否启用WORM特性。
  compliance_rule.is_cross_account_backup_forced
    boolean    是否开启强制跨账号备份
  compliance_rule.description
    string    规则描述
  compliance_rule.created
    integer    规则创建时间
  compliance_rule.updated
    integer    规则更新时间
  compliance_rule.name
    string    合规规则名称
  resource_count_list.[N].resource_type
    string    资源类型
  resource_count_list.[N].count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_rule": "[{\"key\": \"CCE-Dynamic-Provisioning-Node\"},{\"key\":\"CCE-Cluster-ID\",\"value\":\"e84d639a-c116-11ef-bfed-0255ac100b05\"}]",
  "apply_type": 1,
  "compliance_rule": {
    "backup_type": null,
    "description": null,
    "domain_id": null,
    "force_across_account_backup": null,
    "id": "681b02fba21b7c331d81115d",
    "is_system_embedded": null,
    "local_backup_enabled": null,
    "local_backup_frequency": null,
    "local_backup_retention": null,
    "local_worm_enabledd": null,
    "remote_backup_enabled": null,
    "remote_backup_retention": null,
    "remote_worm_enabled": null,
    "resource_type": null
  },
  "description": "test",
  "domain_id": "3e11d1ca792a47f2b1367fe4xxxxxxxx",
  "id": "681da0a7c8260149212e03ec",
  "organization_id": null,
  "project_id": null,
  "providers": [
    "ecs",
    "evs"
  ],
  "resource_count_list": null,
  "resource_level": 5,
  "resource_level_name": "一般"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCC.00000006",
  "error_msg": "Failed to check input parameter. Error: need input compliance id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
