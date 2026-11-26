# StartProtection

开启勒索病毒防护，请保证该region有cbr云备份服务，勒索服务与云备份服务有关联关系。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ransomware/protection/open`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --agent_id_list.[N]
    required    array<string>    body    **参数解释**:
    开启防护的Agent id列表
    **约束限制**:
    不涉及
    **取值范围**:
    列表条数0-64
    **默认取值**:
    不涉及
  --backup_protection_status
    required    string    body    **参数解释**:
    是否服务器备份，若选择开启服务器备份，则backup_cycle必填
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - closed ：关闭。
      - opened ：开启。
    
    **默认取值**:
    不涉及
  --host_id_list.[N]
    required    array<string>    body    **参数解释**:
    开启防护的host id列表
    **约束限制**:
    不涉及
    **取值范围**:
    列表条数0-64
    **默认取值**:
    不涉及
  --operating_system
    required    string    body    **参数解释**:
    策略支持的操作系统
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
    
    **默认取值**:
    不涉及
  --ransom_protection_status
    required    string    body    **参数解释**:
    勒索防护是否开启，若开启勒索病毒防护，则必填protection_policy_id或者create_protection_policy其中一项。
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - closed ：关闭。
      - opened ：开启。
    
    **默认取值**:
    不涉及
  --backup_cycle.enabled
    optional    boolean    body    **参数解释**:
    策略是否启用
    **约束限制**:
    不涉及
    **取值范围**:
    - true：策略已启用
    - false：策略未启用
    
    **默认取值**:
    true
  --backup_cycle.operation_definition.day_backups
    optional    integer    body    **参数解释**:
    保留日备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --backup_cycle.operation_definition.max_backups
    optional    integer    body    **参数解释**:
    单个备份对象自动备份的最大备份数。-1代表不按备份数清理。若该字段和retention_duration_days字段同时为空，备份会永久保留。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为-1或1-99999
    **默认取值**:
    -1
  --backup_cycle.operation_definition.month_backups
    optional    integer    body    **参数解释**:
    保留月备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --backup_cycle.operation_definition.retention_duration_days
    optional    integer    body    **参数解释**:
    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。若该字段和max_backups参数同时为空，备份会永久保留。
    **约束限制**:
    不涉及
    **取值范围**:
    取值范围-1-99999
    **默认取值**:
    -1
  --backup_cycle.operation_definition.timezone
    optional    string    body    **参数解释**:
    用户所在时区，格式形如UTC+08:00
    **约束限制**:
    若没有选择年备，月备，周备，日备中任一参数，则不能选择该参数。
    **取值范围**:
    - UTC+05:00
    - UTC+06:00
    - UTC+07:00
    ...
    **默认取值**:
    不涉及
  --backup_cycle.operation_definition.week_backups
    optional    integer    body    **参数解释**:
    保留周备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --backup_cycle.operation_definition.year_backups
    optional    integer    body    **参数解释**:
    保留年备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --backup_cycle.policy_id
    optional    string    body    **参数解释**:
    策略ID，若开启防护时开启备份防护，该字段必选
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
  --backup_cycle.trigger.properties.pattern.[N]
    optional    array<string>    body    **参数解释**:
    调度规则。若开启勒索防护时开启备份功能，则该字段必选。
    **约束限制**:
    限制24条规则。
    **取值范围**:
    调度器的调度规则，可参照iCalendar RFC 2445规范中的事件规则，但仅支持FREQ、BYDAY、BYHOUR、BYMINUTE、INTERVAL等参数，其中FREQ仅支持WEEKLY和DAILY，BYDAY支持一周七天（MO、TU、WE、TH、FR、SA、SU），BYHOUR支持0-23小时，BYMINUTE支持0-59分钟，并且间隔不能小于一小时，一天最大24个时间点。例如，周一到周天，每天14:00调度，其规则为：'FREQ=WEEKLY;BYDAY=MO，TU，WE，TH，FR，SA，SU;BYHOUR=14;BYMINUTE=00'。每天14:00调度，其规则为'FREQ=DAILY;INTERVAL=1;BYHOUR=14;BYMINUTE=00'。
     **默认取值**:
    不涉及
  --backup_policy_id
    optional    string    body    **参数解释**:
    备份策略ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --backup_resources.resource_list.[N].history_backup_status
    optional    string    body    **参数解释**:
    历史开启备份状态，通过筛选可用服务器的error_message或者status判断，如果error_message为空，则没有开启备份，该字段为closed；若不为空，则为opened
    **约束限制**:
    不涉及
    **取值范围**:
    - closed：关闭备份
    - opened：开启备份
    
    **默认取值**:
    不涉及
  --backup_resources.resource_list.[N].host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
  --backup_resources.vault_id
    optional    string    body    **参数解释**:
    选择需要绑定的存储库ID，不为空
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --create_protection_policy.bait_protection_status
    optional    string    body    **参数解释**:
    是否开启诱饵防护，新建防护策略则必填。
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下1种：
      - opened ：开启。
    
    **默认取值**:
    不涉及
  --create_protection_policy.exclude_directory
    optional    string    body    **参数解释**:
    排除目录(选填)
    **约束限制**:
    多个目录请用英文分号隔开，最多支持填写20个排除目录
    **取值范围**:
    字符长度0-128位，特殊符号只允许使用._-+，不能以空格开头，防护目录长度不得超过256个字符。
    **默认取值**:
    不涉及
  --create_protection_policy.operating_system
    optional    string    body    **参数解释**:
    支持该策略的操作系统，新建防护策略则必填
    **约束限制**:
    不涉及
    **取值范围**:
    包含两种：
      - Windows : Windows系统
      - Linux : Linux系统
    
    **默认取值**:
    不涉及
  --create_protection_policy.policy_id
    optional    string    body    **参数解释**:
    策略ID，新建策略可不填。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --create_protection_policy.policy_name
    optional    string    body    **参数解释**:
    策略名称，新建防护策略则必填
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --create_protection_policy.process_whitelist.[N].hash
    optional    string    body    **参数解释**:
    进程hash
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --create_protection_policy.process_whitelist.[N].path
    optional    string    body    **参数解释**:
    进程路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --create_protection_policy.protection_directory
    optional    string    body    **参数解释**:
    防护目录，新建防护策略则必填。
    **约束限制**:
    多个目录请用英文分号隔开，最多支持填写20个防护目录
    **取值范围**:
    字符长度0-128位，特殊符号只允许使用._-+，不能以空格开头，防护目录长度不得超过256个字符。
    **默认取值**:
    不涉及
  --create_protection_policy.protection_mode
    optional    string    body    **参数解释**:
    防护动作，新建防护策略则必填
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - alarm_and_isolation ：告警并自动隔离。
      - alarm_only ：仅告警。
    
    **默认取值**:
    不涉及
  --create_protection_policy.protection_type
    optional    string    body    **参数解释**:
    需要防护的文件类型，新建防护策略则必填
    **约束限制**:
    不涉及
    **取值范围**:
    txt、csv、rtf、doc、docx、xls、xlsx、ppt、pptx、pdf、xml、json、sql、mdf、dbf、ldf、db、myd、wdb、si、cfs、cfe、fnm、fdx、fdt、tvx、tvf、tvd、tim、nvd、nvm、dvd、dvm、jpeg、bmp、gif、png、tiff、eps、mp3、mp4、avi、mpg、wmv、RMVB、mov、3pg、swf、flv、rar、gz、tgz、zip、7z、cpp、c、java、asp、php、python、html、js、vdi、vmdk、vdx、ovf、qcow2、vmem、vswp、img、bak、back、cer、crt、pem、key、csr
    **默认取值**:
    不涉及
  --create_protection_policy.runtime_detection_status
    optional    string    body    **参数解释**:
    是否运行时检测
    **约束限制**:
    不涉及
    **取值范围**:
    暂时只有关闭一种状态，为预留字段。
      - closed ：关闭。
    
    **默认取值**:
    不涉及
  --protection_policy_id
    optional    string    body    **参数解释**:
    勒索防护策略ID，若开启勒索防护，选择已有策略防护，则该字段必选。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS StartProtection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS StartProtection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "backup_cycle": {
      "enabled": true,
      "operation_definition": {
        "day_backups": 0,
        "max_backups": 1,
        "month_backups": 1,
        "retention_duration_days": 0,
        "timezone": "string",
        "week_backups": 0,
        "year_backups": 0
      },
      "policy_id": "f75b333f-f42c-4ea4-b990-5e9be129797f",
      "trigger": {
        "properties": {
          "pattern": [
            {}
          ]
        }
      }
    },
    "backup_policy_id": "string",
    "backup_protection_status": "string",
    "backup_resources": {
      "resource_list": [
        {
          "history_backup_status": "opened",
          "host_id": "string"
        }
      ],
      "vault_id": "string"
    },
    "create_protection_policy": {
      "bait_protection_status": "string",
      "exclude_directory": "string",
      "operating_system": "string",
      "policy_id": "string",
      "policy_name": "policy_name",
      "process_whitelist": [
        {
          "hash": "string",
          "path": "string"
        }
      ],
      "protection_directory": "protection_directory",
      "protection_mode": "string",
      "protection_type": "protection_type",
      "runtime_detection_status": "string"
    },
    "host_id_list": [
      {}
    ],
    "operating_system": "string",
    "protection_policy_id": "string",
    "ransom_protection_status": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS StartProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
