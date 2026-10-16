# ShowUpgradeCandidateVersionsDetails

查询实例可升级版本。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/db-upgrade/candidate-versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言[zh-cn, en-us]。
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowUpgradeCandidateVersionsDetails --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  upgrade_type_list.[N].upgrade_type
    string    升级类型,grey=灰度升级,inplace=就地升级,hotfix=热补丁升级。
  upgrade_type_list.[N].enable
    boolean    可用，不可用。
  upgrade_type_list.[N].upgrade_action_list.[N].upgrade_action
    string    升级操作,upgrade=升级,upgradeAutoCommit=升级自动提交,commit=提交,rollback=回滚。
  upgrade_type_list.[N].upgrade_action_list.[N].enable
    boolean    可用，不可用。
  upgrade_type_list.[N].is_parallel_upgrade
    boolean    是否正在进行AZ内并行升级。
    -true：当前实例处于灰度升级的升级待观察升级方式中，已选择了AZ内并行升级方式，后续无法更改。 -false：当前实例处于升级流程中，未选择AZ内并行升级的方式，后续无法更改。null：当前实例尚未处于升级流程中。
  rollback_enabled
    boolean    是否可以回滚，true可以回滚，false不可以回滚。
  source_version
    string    原版本
  target_version
    string    升级目标版本，没有在滚动升级中返回null。
  roll_upgrade_progress.upgraded_dn_group_numbers
    string    已升级分片数，非独立部署返回null。
  roll_upgrade_progress.total_dn_group_numbers
    string    总分片数，非独立部署返回null。
  roll_upgrade_progress.not_fully_upgraded_az
    string    未完成升级的az，以“,”隔开，独立部署返回null。
  roll_upgrade_progress.already_upgraded_az
    string    已升级az，以“,”隔开，独立部署返回null。
  roll_upgrade_progress.az_description_map.{*}
    string    az描述键值对Map<String,String>。
  upgrade_candidate_versions.[N]
    array<string>    可以升级的版本，包括大小版本，滚动升级中返回空数组。
  hotfix_upgrade_candidate_versions.[N]
    array<string>    可以升级的热补丁版本，滚动升级中返回空数组。
  hotfix_rollback_candidate_versions.[N]
    array<string>    可以回滚的热补丁版本，滚动升级中返回空数组。
  hotfix_upgrade_infos.[N].version
    string    热补丁版本。
  hotfix_upgrade_infos.[N].common_patch
    string    通用/非通用补丁信息。
    枚举值：
      "common": 通用补丁。
      "certain": 定制补丁。
  hotfix_upgrade_infos.[N].backup_sensitive
    boolean    是否和备份相关。
  hotfix_upgrade_infos.[N].descripition
    string    补丁的描述信息。
  hotfix_rollback_infos.[N].version
    string    热补丁版本。
  hotfix_rollback_infos.[N].common_patch
    string    通用/非通用补丁信息。
    枚举值：
      "common": 通用补丁。
      "certain": 定制补丁。
  hotfix_rollback_infos.[N].backup_sensitive
    boolean    是否和备份相关。
  hotfix_rollback_infos.[N].descripition
    string    补丁的描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hotfix_rollback_candidate_versions": [],
  "hotfix_rollback_infos": [],
  "hotfix_upgrade_candidate_versions": [],
  "hotfix_upgrade_infos": [],
  "roll_upgrade_progress": {
    "already_upgraded_az": "",
    "az_description_map": {
      "cn-southwest-244a": "az1",
      "cn-southwest-244b": "az2",
      "cn-southwest-244c": "az3"
    },
    "not_fully_upgraded_az": "cn-southwest-244a,cn-southwest-244b,cn-southwest-244c"
  },
  "rollback_enabled": false,
  "target_version": "V2.0-8.102.0",
  "upgrade_candidate_versions": [],
  "upgrade_type_list": [
    {
      "enable": true,
      "is_parallel_upgrade": null,
      "upgrade_action_list": [
        {
          "enable": false,
          "upgrade_action": "commit"
        },
        {
          "enable": false,
          "upgrade_action": "rollback"
        },
        {
          "enable": false,
          "upgrade_action": "upgrade"
        },
        {
          "enable": false,
          "upgrade_action": "upgradeAutoCommit"
        }
      ],
      "upgrade_type": "grey"
    },
    {
      "enable": false,
      "is_parallel_upgrade": null,
      "upgrade_action_list": null,
      "upgrade_type": "hotfix"
    },
    {
      "enable": true,
      "is_parallel_upgrade": null,
      "upgrade_action_list": [
        {
          "enable": false,
          "upgrade_action": "commit"
        }
      ],
      "upgrade_type": "inplace"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
