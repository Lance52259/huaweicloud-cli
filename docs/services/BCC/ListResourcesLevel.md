# ListResourcesLevel

列举资源分级

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/resource-levels`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --compliance_rule_id
    optional    string    query    合规规则ID
  --limit
    optional    integer    query    本次请求返回的最大记录条数。
  --offset
    optional    integer    query    偏移量
  --provider
    optional    string    query    云服务类型：ecs-云服务器，evs-云硬盘，sfsturbo-高性能文件存储，workspace-云桌面，rds-关系型数据库，gaussdb-高斯数据库
```

## 请求示例

1. 执行 `hcloud BCC ListResourcesLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListResourcesLevel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "compliance_rule_id": "value",
    "limit": 1,
    "offset": 1,
    "provider": "value"
  }
}
```

```bash
hcloud BCC ListResourcesLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_level_list.[N].id
    string    资源分级ID
  resource_level_list.[N].resource_level_name
    string    资源分级名称
  resource_level_list.[N].providers.[N]
    array<string>    资源类型
  resource_level_list.[N].resource_level
    integer    资产级别，支持五级 。1公开，2一般，3关键，4重要，5核心
  resource_level_list.[N].description
    string    描述
  resource_level_list.[N].domain_id
    string    账户ID
  resource_level_list.[N].organization_id
    string    组织ID
  resource_level_list.[N].project_id
    string    企业项目ID
  resource_level_list.[N].apply_type
    integer    应用方式。1：按标签匹配；2：按照资源类型和资源名称正则匹配；3：按照资源ID
  resource_level_list.[N].apply_rule
    string    应用的规则
  resource_level_list.[N].compliance_rule.id
    string    id
  resource_level_list.[N].compliance_rule.is_system_embedded
    boolean    是否系统内置规则
  resource_level_list.[N].compliance_rule.domain_id
    string    账号ID
  resource_level_list.[N].compliance_rule.resource_type
    string    资源类型
  resource_level_list.[N].compliance_rule.backup_type
    string    备份类型
  resource_level_list.[N].compliance_rule.local_backup_enabled
    boolean    是否启用本地备份
  resource_level_list.[N].compliance_rule.local_backup_retention
    integer    本地备份副本保留时长
  resource_level_list.[N].compliance_rule.local_backup_frequency.type
    string    备份频率类型，可选daily weekly
  resource_level_list.[N].compliance_rule.local_backup_frequency.times_per_day
    integer    每日执行次数
  resource_level_list.[N].compliance_rule.local_backup_frequency.interval
    integer    daily类型下，间隔多少天，默认值：1
  resource_level_list.[N].compliance_rule.local_backup_frequency.days_of_week.[N]
    array<string>    如果type是weekly必选，表示一周内那些天备份 如：["MO", "TU", "WE", "TH", "FR", "SA", "SU"]
  resource_level_list.[N].compliance_rule.remote_backup_enabled
    boolean    是否启用异地复制。
  resource_level_list.[N].compliance_rule.remote_backup_retention
    integer    异地复制副本保留时长。
  resource_level_list.[N].compliance_rule.local_worm_enabled
    boolean    本地副本是否启用WORM特性。
  resource_level_list.[N].compliance_rule.remote_worm_enabled
    boolean    异地复制副本是否启用WORM特性。
  resource_level_list.[N].compliance_rule.is_cross_account_backup_forced
    boolean    是否开启强制跨账号备份
  resource_level_list.[N].compliance_rule.description
    string    规则描述
  resource_level_list.[N].compliance_rule.created
    integer    规则创建时间
  resource_level_list.[N].compliance_rule.updated
    integer    规则更新时间
  resource_level_list.[N].compliance_rule.name
    string    合规规则名称
  resource_level_list.[N].resource_count_list.[N].resource_type
    string    资源类型
  resource_level_list.[N].resource_count_list.[N].count
    integer    资源数量
  count
    integer    资源等级总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resource_level_list": [
    {
      "apply_rule": "[{\"key\": \"CCE-Dynamic-Provisioning-Node\"},{\"key\":\"CCE-Cluster-ID\",\"value\":\"e84d639a-c116-11ef-bfed-0255ac100b05\"}]",
      "apply_type": 1,
      "compliance_rule": {
        "backup_type": "full_backup",
        "description": "this is a compliance rule",
        "domain_id": "****",
        "id": "681b02fba21b7c331d81115d",
        "is_cross_account_backup_forced": true,
        "is_system_embedded": false,
        "local_backup_enabled": true,
        "local_backup_frequency": {
          "interval": 1,
          "times_per_day": 1,
          "type": "daily"
        },
        "local_backup_retention": 11,
        "local_worm_enabled": true,
        "remote_backup_enabled": true,
        "remote_backup_retention": 10,
        "remote_worm_enabled": false,
        "resource_type": "cbr"
      },
      "description": "test",
      "domain_id": "*****",
      "id": "681b006230b4511a437d6fce",
      "organization_id": null,
      "project_id": null,
      "providers": [
        "ecs",
        "evs"
      ],
      "resource_count_list": [
        {
          "count": 5,
          "resource_type": "evs"
        },
        {
          "count": 3,
          "resource_type": "ecs"
        }
      ],
      "resource_level": 5,
      "resource_level_name": "一般"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
