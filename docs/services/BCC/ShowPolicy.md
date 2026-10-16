# ShowPolicy

查询指定策略

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --policy_id
    required    string    path    策略Id
```

## 请求示例

```bash
hcloud BCC ShowPolicy --cli-profile=profileName --domain_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protection_type
    string    保护类型
  id
    string    策略ID
  enabled
    boolean    是否启用策略
  cyber
    string    是否启用加密
  name
    string    区域名称
  region_id
    string    区域ID
  storage_type
    string    存储类型，默认obs
  policy_type
    string    策略类型
  service_type
    string    保护服务类型
  cbr_policy_detail.id
    string    策略ID
  cbr_policy_detail.resource_name
    string    资源名称
  cbr_policy_detail.provider
    string    资源归属云服务
  cbr_policy_detail.region_id
    string    区域ID
  cbr_policy_detail.domain_id
    string    账号ID
  cbr_policy_detail.project_id
    string    项目ID
  cbr_policy_detail.enterprise_project_id
    string    企业项目ID
  cbr_policy_detail.resource_label.[N].key
    string    键。
    
    key最大长度为36个字符。
    
    key不能为空字符串。
    
    key前后空格会被丢弃。
    
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
  cbr_policy_detail.resource_label.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
  cbr_policy_detail.resource_detail.enable_acceleration
    boolean    跨区域复制时，是否启用加速从而缩减复制的时间，如果不指定，默认不启用加速。
  cbr_policy_detail.resource_detail.full_backup_interval
    integer    每间隔多少次执行一次全量备份，当取值为 -1 时，不执行全量备份。最小值：-1，最大值：100。
  cbr_policy_detail.resource_detail.destination_project_id
    string    复制的目标项目ID，仅在跨区域复制时才会使用并且必须指定。
  cbr_policy_detail.resource_detail.operation_type
    string    数据保护类型
  cbr_policy_detail.resource_detail.timezone
    string    用户所在时区,格式形如UTC+08:00。
  cbr_policy_detail.resource_detail.week_backups
    integer    保留周备个数，该备份不受保留最大备份数限制。取值为0到100。
  cbr_policy_detail.resource_detail.pattern
    string    pattern
  cbr_policy_detail.resource_detail.destination_region
    string    目标region
  cbr_policy_detail.resource_detail.retention_duration_days
    integer    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。
  cbr_policy_detail.resource_detail.enabled
    boolean    是否启用
  cbr_policy_detail.resource_detail.day_backups
    integer    保留日备个数，该备份不受保留最大备份数限制。取值为0到100。
  cbr_policy_detail.resource_detail.associate_vaults.[N].destination_vault_id
    string    目标region vaultId
  cbr_policy_detail.resource_detail.associate_vaults.[N].vault_id
    string    vaultId
  cbr_policy_detail.resource_detail.start_time
    string    开始时间start_time
  cbr_policy_detail.resource_detail.max_backups
    integer    最大备份数量max_backups
  cbr_policy_detail.resource_detail.year_backups
    integer    保留年备个数，该备份不受保留最大备份数限制。取值为0到100。
  cbr_policy_detail.resource_detail.month_backups
    integer    保留月备个数，该备份不受保留最大备份数限制。取值为0到100。
  cbr_policy_detail.resource_detail.cross_account_urn
    string    账号备份的账号urn
  db_policy_detail.backup_policy.keep_days
    integer    备份保留时长
  db_policy_detail.backup_policy.start_time
    string    备份开始时间
  db_policy_detail.backup_policy.period
    string    备份周期，一周哪几天
  db_policy_detail.backup_policy.differential_period
    integer    gaussdb差异备份周期
  db_policy_detail.backup_policy.rate_limit
    integer    gaussdb备份限速
  db_policy_detail.backup_policy.prefetch_block
    integer    gaussdb预取页面个数
  db_policy_detail.backup_policy.file_split_size
    integer    gaussdb文件拆分大小
  db_policy_detail.backup_policy.enable_standby_backup
    boolean    gaussdb是否启用standby备份
  db_policy_detail.offsite_backup_policy.[N].keep_days
    integer    复制保留时长
  db_policy_detail.offsite_backup_policy.[N].backup_type
    string    备份类型，增量或全量
  db_policy_detail.offsite_backup_policy.[N].destination_region
    string    目标区域ID
  db_policy_detail.offsite_backup_policy.[N].destination_projectId
    string    目标项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cbr_policy_detail": {
    "domain_id": "06dde4de1800d3f50f52c002xxxxxxxx",
    "enterprise_project_id": "0",
    "id": "ea713666-ac59-4e95-ac95-3cd6089baa73",
    "project_id": "06dde4de1800d3f50f52c002xxxxxxxx",
    "provider": "cbr",
    "region_id": "region-xx",
    "resource_detail": {
      "associate_vaults": [],
      "cross_account_urn": "",
      "day_backups": 0,
      "destination_project_id": "",
      "destination_region": "",
      "enable_acceleration": false,
      "enabled": true,
      "full_backup_interval": 100,
      "max_backups": -1,
      "month_backups": 100,
      "operation_type": "backup",
      "pattern": "BEGIN:VEVENT\nRRULE:FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00\nEND:VEVENT",
      "retention_duration_days": -1,
      "start_time": "2025-05-06 07:53:29Z",
      "timezone": "UTC+08:00",
      "week_backups": 0,
      "year_backups": 100
    },
    "resource_label": [],
    "resource_name": "robin-test-policy002"
  },
  "cyber": "true",
  "enabled": true,
  "id": "ea713666-ac59-4e95-ac95-3cd6089baa73",
  "name": "robin-test-policy002",
  "policy_type": "cbr_local_policy",
  "protection_type": "backup",
  "region_id": "region-xx",
  "service_type": "string",
  "storage_type": "obs"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
