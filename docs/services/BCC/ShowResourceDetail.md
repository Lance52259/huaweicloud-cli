# ShowResourceDetail

查看资源详情

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/resources/{{resource_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --resource_id
    required    string    path    资源ID
```

## 请求示例

```bash
hcloud BCC ShowResourceDetail --cli-profile=profileName --domain_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资源ID
  resource_name
    string    资源名称
  provider
    string    云服务名称
  resource_type
    string    资源类型
  region_id
    string    区域ID
  project_id
    string    Openstack中的项目ID
  project_name
    string    Openstack中的项目名称
  ep_id
    string    企业项目ID
  ep_name
    string    企业项目名称
  resource_detail.{*}
    object    资源详细属性
  state
    string    资源状态
  resource_level.id
    string    ID
  resource_level.resource_level_name
    string    资源等级名称
  resource_level.providers.[N]
    array<string>    云服务
  resource_level.resource_level
    integer    重要程度
  resource_level.domain_id
    string    账户ID
  resource_level.description
    string    描述
  resource_level.apply_type
    integer    应用方式
  resource_level.apply_rule
    string    应用规则
  resource_level.compliance_rule_id
    string    合规规则ID
  is_level_manual
    boolean    等级是否手动指定
  snapshot_backup_flag
    boolean    快照备份是否开启
  local_backup_flag
    boolean    本地备份是否开启
  remote_backup_flag
    boolean    异地备份是否开启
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
  inventory_result
    string    资源保护状态
  local_vaults.[N]
    array<string>    本地备份存储库
  remote_vaults.[N]
    array<string>    异地备份存储库
  compliance_result
    string    资产合规盘点结果
  compliance_detail
    string    资产合规盘点明细，合规校验针对local_backup_enabled,local_backup_frequency, local_worm_enabled, local_backup_retention 等每一项都给出规则要求值，资源实际值，是否满足匹配。结合多项给出最终的匹配结果。
  tags.[N].key
    string    标签的键
  tags.[N].value
    string    标签的值
  domain_id
    string    账户ID
  resource_created
    integer    资源创建时间
  resource_updated
    integer    资源更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_detail": null,
  "compliance_result": null,
  "compliance_rule": null,
  "domain_id": "3e11d1ca792a47f2b1367fe4xxxxxxxx",
  "ep_id": "0",
  "ep_name": "default",
  "id": "33f4c9db-9bc5-4140-853e-665a70561cdc",
  "inventory_result": "unprotected",
  "is_level_manual": false,
  "local_backup_flag": false,
  "local_vaults": null,
  "project_id": "1d9c62d1534b4f7394e4a0a363560826",
  "project_name": "cn-southwest-242",
  "provider": "ecs",
  "region_id": "cn-southwest-242",
  "remote_backup_flag": false,
  "remote_vaults": null,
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
      "NO_INSTANCEName": "NO_INSTANCE-001982ea",
      "host": "69cc4c3c9bdf9ab5880cc3d24f0076d2568beedaa7a51c5127f1e906",
      "hostName": "ecs-a60d-ims",
      "hypervisorHostName": "69cc4c3c9bdf9ab5880cc3d24f0076d2568beedaa7a51c5127f1e906",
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
