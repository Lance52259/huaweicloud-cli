# ListResources

查询资源列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --compliance_result
    optional    string    query    资源合规结果,complete_match,partial_match,no_match
  --compliance_rule_matched
    optional    boolean    query    合规规则是否符合，必须搭配compliance_rule_type使用
  --compliance_rule_type
    optional    string    query    合规规则类型,local_backup_enabled,local_backup_retention,local_backup_frequency,remote_backup_enabled,remote_backup_retention,local_worm_enabledd,remote_worm_enabled,is_cross_account_backup_forced
  --id
    optional    string    query    资源ID
  --inventory_result
    optional    string    query    资源保护状态,unprotected,protected
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --name
    optional    string    query    资源名称
  --provider
    optional    string    query    云服务类型，如ecs,evs,sfsturbo,workspace,rds,gaussdb
  --region_id
    optional    string    query    区域ID
  --resource_level_id
    optional    string    query    资源等级定义ID
  --resource_level_name
    optional    string    query    资源等级名称
  --tags
    optional    string    query    标签列表, 标签值的格式为key或key=value,用英文逗号分隔，最多支持5对标签的查询，超过5对的只生效前5对
  --vault_id
    optional    string    query    CBR存储库ID
  --vault_name
    optional    string    query    CBR存储库名称
```

## 请求示例

1. 执行 `hcloud BCC ListResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "compliance_result": "value",
    "compliance_rule_matched": true,
    "compliance_rule_type": "value",
    "id": "value",
    "inventory_result": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "provider": "value",
    "region_id": "value",
    "resource_level_id": "value",
    "resource_level_name": "value",
    "tags": "value",
    "vault_id": "value",
    "vault_name": "value"
  }
}
```

```bash
hcloud BCC ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].id
    string    资源ID
  resources.[N].resource_name
    string    资源名称
  resources.[N].provider
    string    云服务名称
  resources.[N].resource_type
    string    资源类型
  resources.[N].region_id
    string    区域ID
  resources.[N].project_id
    string    Openstack中的项目ID
  resources.[N].project_name
    string    Openstack中的项目名称
  resources.[N].ep_id
    string    企业项目ID
  resources.[N].ep_name
    string    企业项目名称
  resources.[N].resource_detail.{*}
    object    资源详细属性
  resources.[N].state
    string    资源状态，保有中（Normal）/已删除(Deleted)
  resources.[N].resource_level.id
    string    ID
  resources.[N].resource_level.resource_level_name
    string    资源等级名称
  resources.[N].resource_level.providers.[N]
    array<string>    云服务
  resources.[N].resource_level.resource_level
    integer    重要程度
  resources.[N].resource_level.domain_id
    string    账户ID
  resources.[N].resource_level.description
    string    描述
  resources.[N].resource_level.apply_type
    integer    应用方式
  resources.[N].resource_level.apply_rule
    string    应用规则
  resources.[N].resource_level.compliance_rule_id
    string    合规规则ID
  resources.[N].is_level_manual
    boolean    等级是否手动指定
  resources.[N].snapshot_backup_flag
    boolean    快照备份是否开启
  resources.[N].local_backup_flag
    boolean    本地备份是否开启
  resources.[N].local_backup_policy_ids.[N]
    array<string>    本地备份策略
  resources.[N].remote_backup_flag
    boolean    异地备份是否开启
  resources.[N].remote_backup_policy_ids.[N]
    array<string>    异地备份策略
  resources.[N].compliance_rule.id
    string    id
  resources.[N].compliance_rule.is_system_embedded
    boolean    是否系统内置规则
  resources.[N].compliance_rule.domain_id
    string    账号ID
  resources.[N].compliance_rule.resource_type
    string    资源类型
  resources.[N].compliance_rule.backup_type
    string    备份类型
  resources.[N].compliance_rule.local_backup_enabled
    boolean    是否启用本地备份
  resources.[N].compliance_rule.local_backup_retention
    integer    本地备份副本保留时长
  resources.[N].compliance_rule.local_backup_frequency.type
    string    备份频率类型，可选daily weekly
  resources.[N].compliance_rule.local_backup_frequency.times_per_day
    integer    每日执行次数
  resources.[N].compliance_rule.local_backup_frequency.interval
    integer    daily类型下，间隔多少天，默认值：1
  resources.[N].compliance_rule.local_backup_frequency.days_of_week.[N]
    array<string>    如果type是weekly必选，表示一周内那些天备份 如：["MO", "TU", "WE", "TH", "FR", "SA", "SU"]
  resources.[N].compliance_rule.remote_backup_enabled
    boolean    是否启用异地复制。
  resources.[N].compliance_rule.remote_backup_retention
    integer    异地复制副本保留时长。
  resources.[N].compliance_rule.local_worm_enabled
    boolean    本地副本是否启用WORM特性。
  resources.[N].compliance_rule.remote_worm_enabled
    boolean    异地复制副本是否启用WORM特性。
  resources.[N].compliance_rule.is_cross_account_backup_forced
    boolean    是否开启强制跨账号备份
  resources.[N].compliance_rule.description
    string    规则描述
  resources.[N].compliance_rule.created
    integer    规则创建时间
  resources.[N].compliance_rule.updated
    integer    规则更新时间
  resources.[N].compliance_rule.name
    string    合规规则名称
  resources.[N].inventory_result
    string    资源保护状态
  resources.[N].local_vaults_brief.[N].id
    string    CBR存储库ID
  resources.[N].local_vaults_brief.[N].name
    string    CBR存储库名称
  resources.[N].remote_vaults_brief.[N].id
    string    CBR存储库ID
  resources.[N].remote_vaults_brief.[N].name
    string    CBR存储库名称
  resources.[N].compliance_result
    string    资产合规盘点结果
  resources.[N].compliance_detail
    string    资产合规盘点明细，合规校验针对local_backup_enabled,local_backup_frequency, local_worm_enabled, local_backup_retention 等每一项都给出规则要求值，资源实际值，是否满足匹配。结合多项给出最终的匹配结果。
  resources.[N].tags.[N].{*}
    string    标签键值对
  resources.[N].copies_count
    integer    副本数量
  resources.[N].domain_id
    string    账号ID
  resources.[N].resource_created
    integer    资源创建事时间
  resources.[N].resource_updated
    integer    资源更新时间
  count
    integer    资源总数
  next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "compliance_detail": null,
      "compliance_result": null,
      "compliance_rule": null,
      "copies_count": 0,
      "domain_id": "3e11d1ca792a47f2b1367fe4xxxxxxxx",
      "ep_id": "0",
      "ep_name": "default",
      "id": "33f4c9db-9bc5-4140-853e-665a70561cdc",
      "inventory_result": "unprotected",
      "is_level_manual": false,
      "local_backup_flag": false,
      "local_vaults_brief": null,
      "project_id": "1d9c62d1534b4f7394e4a0a363560826",
      "project_name": "cn-southwest-242",
      "provider": "ecs",
      "region_id": "cn-southwest-242",
      "remote_backup_flag": false,
      "remote_vaults_brief": null,
      "resource_detail": {
        "flavor": {
          "disk": "0",
          "id": "s6.small.1",
          "name": "s6.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "metadata": {
          "chargingMode": "0",
          "imageName": "test",
          "meteringImageId": "b113b522-cab5-4702-91bc-47e7daa85684",
          "meteringImageType": "private",
          "meteringResourcesPerCode": "s6.small.1.linux",
          "osBit": "64",
          "osType": "Linux",
          "vpcId": "6308e508-d9b6-4d30-9110-8001ae51f206"
        },
        "osextsrvattr": {
          "host": "69cc4c3c9bdf9ab5880cc3d24f0076d2568beedaa7a51c5127f1e906",
          "hostName": "ecs-a60d-ims",
          "hypervisorHostName": "69cc4c3c9bdf9ab5880cc3d24f0076d2568beedaa7a51c5127f1e906",
          "instanceName": "instance-001982ea",
          "kernelId": "",
          "launchIndex": "0",
          "ramdiskId": "",
          "reservationId": "r-bmlhsr0r",
          "rootDeviceName": "/dev/vda"
        },
        "schedulerHints": {}
      },
      "resource_level": null,
      "resource_name": "ecs-a60d-ims",
      "resource_type": "cloudservers",
      "snapshot_backup_flag": false,
      "state": "Failed",
      "tags": [
        {
          "key": "test",
          "value": "test"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
