# BatchCheckResults

批量查询任务的预检查结果。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-precheck-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --jobs.[N]
    required    array<string>    body    **参数解释**：
    
    批量查询任务ID列表，通过该参数指定需要查询预检查结果的一个或多个任务。
    
    **约束限制**：
    
    - 不能包含空对象。
    - 集合中的元素取值严格匹配UUID规则。
    - 任务id不能重复。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchCheckResults/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchCheckResults/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchCheckResults/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].precheck_id
    string    **参数解释**：
    
    查询预检查结果的任务ID，用于唯一标识一个预检查任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].result
    boolean    **参数解释**：
    
    预检查结果是否通过，标识任务预检查的整体通过情况。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：预检查通过，通过后才可进行启动任务
    - false：预检查未通过，需查看precheck_result中的具体失败项
    
    **默认取值**：
    
    不涉及
  results.[N].process
    string    **参数解释**：
    
    预检查进度百分比，表示预检查任务的执行进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0%-100%。
    
    **默认取值**：
    
    不涉及
  results.[N].total_passed_rate
    string    **参数解释**：
    
    预检查通过百分比，表示预检查项中通过的占比。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    0%-100%。
    
    **默认取值**：
    
    不涉及
  results.[N].rds_instance_id
    string    **参数解释**：
    
    RDS实例ID，用于标识关联的华为云RDS数据库实例。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].item
    string    **参数解释**：
    
    预检查的具体检查项名称，用于标识预检查中执行的具体检查项目。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].result
    string    **参数解释**：
    
    预检查项的检查结果，表示该检查项是否通过。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - PASSED：通过
    - ALARM：告警
    - FAILED：失败
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].failed_reason
    string    **参数解释**：
    
    预检查项的失败原因，当检查结果为FAILED或ALARM时返回的具体失败描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].data
    string    **参数解释**：
    
    预检查项的加密数据，包含检查项的详细检测数据，以JSON格式加密返回。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].raw_error_msg
    string    **参数解释**：
    
    原始错误信息，预检查过程中产生的原始错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].group
    string    **参数解释**：
    
    检查项分组，用于将预检查项按类别归类展示。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].failed_sub_jobs.[N].id
    string    **参数解释**：
    
    预检查失败子任务ID，用于唯一标识一个预检查失败的子任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].failed_sub_jobs.[N].name
    string    **参数解释**：
    
    预检查失败子任务的名称，用于标识失败的子任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_result.[N].failed_sub_jobs.[N].check_result
    string    **参数解释**：
    
    预检查失败子任务的检查结果，表示该子任务的检查是否通过。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "job_direction": "up",
      "precheck_id": "140b5236-88ad-43c8-811c-1268453jb101",
      "precheck_result": [
        {
          "data": "{\"diskSizeTimes\":\"1.5\",\"dstVolumeSize\":\"37660000000\",\"srcIndexSize\":0,\"size\":\"0\",\"srcIndexAmount\":0}",
          "group": "db_disk_size",
          "item": "dstDbDiskSize",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "checkIncreSrcDbExistedInDstDb",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbCharacterSetConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbClockConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbCollationServerConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbIsolationLevelConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbParamConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbServerUuidConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dstMaxAllowedPacketCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "hasForeignKeyOnUnselectedTable",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "innodbStrictModeConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "isUserRequireSslLink",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "sqlModeConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "sqlModeNoEngine",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcBinlogFormatCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcBinlogRowImageCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbBinlogExpireLogsDays",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbBinlogIsOff",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbExistUnsupportEngineTable",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbIndexKeyLength",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbNameContainsUnsupportedSymbols",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbServerIdCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDstTableNameCaseSensitiveCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcHasNoPkTableWhenTgtHasInvisiblePk",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcRoutinesWithoutPrivilegeCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcTableNameContainsNonAscii",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcTriggerAndEventCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcViewNameContainsNonAscii",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srclogSlaveUpdatesCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "userRequirementIsEnoughForDefiner",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "userSelectObjectsCheck",
          "result": "PASSED"
        },
        {
          "data": "",
          "failed_reason": "",
          "group": "db_target_status",
          "item": "dstStatusCheck",
          "result": "PASSED"
        },
        {
          "group": "db_user_privilege",
          "item": "dstDbPrivilegesIsEnough",
          "result": "PASSED"
        },
        {
          "group": "db_user_privilege",
          "item": "srcDbPrivilegesIsEnoughForIncre",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "dbVersionMeetRequirement",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "dstDbVersionSupport",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "srcDbVersionSupport",
          "result": "PASSED"
        },
        {
          "group": "network",
          "item": "dstDbConnection",
          "result": "PASSED"
        },
        {
          "group": "network",
          "item": "srcDbConnection",
          "result": "PASSED"
        }
      ],
      "process": "100%",
      "rds_instance_id": "e05a3679efe241d8b5dee80b17c1a863in01",
      "result": true,
      "total_passed_rate": "100%"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
