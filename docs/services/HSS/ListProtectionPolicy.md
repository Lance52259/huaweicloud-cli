# ListProtectionPolicy

查询勒索病毒的防护策略列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/protection/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-2000000
    **默认取值**:
    0
  --operating_system
    optional    string    query    **参数解释**:
    策略支持的操作系统
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
    **默认取值**:
    不涉及
  --policy_name
    optional    string    query    **参数解释**:
    防护策略名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-255
    **默认取值**:
    不涉及
  --protect_policy_id
    optional    string    query    **参数解释**:
    防护策略id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListProtectionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListProtectionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "operating_system": "value",
    "policy_name": "value",
    "protect_policy_id": "value"
  }
}
```

```bash
hcloud HSS ListProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    策略总数
    **取值范围**:
    取值0-2097152
  data_list.[N].policy_id
    string    **参数解释**:
    策略ID
    **取值范围**:
    字符长度0-128
  data_list.[N].policy_name
    string    **参数解释**:
    防护策略名称
    **取值范围**:
    字符长度1-128
  data_list.[N].protection_mode
    string    **参数解释**:
    防护动作
    **取值范围**:
    包含如下2种。
      - alarm_and_isolation ：告警并自动隔离。
      - alarm_only ：仅告警。
  data_list.[N].bait_protection_status
    string    **参数解释**:
    是否开启诱饵防护
    **取值范围**:
    包含如下1种，默认为开启防护诱饵防护。
      - opened ：开启。
  data_list.[N].deploy_mode
    string    **参数解释**:
    是否开启动态诱饵防护
    **取值范围**:
    包含如下2种，默认为关闭动态诱饵防护。
      - opened ：开启。
      - closed ：关闭。
  data_list.[N].protection_directory
    string    **参数解释**:
    防护目录
    **取值范围**:
    字符长度1-128
  data_list.[N].protection_type
    string    **参数解释**:
    需要防护的文件类型
    **取值范围**:
    txt、csv、rtf、doc、docx、xls、xlsx、ppt、pptx、pdf、xml、json、sql、mdf、dbf、ldf、db、myd、wdb、si、cfs、cfe、fnm、fdx、fdt、tvx、tvf、tvd、tim、nvd、nvm、dvd、dvm、jpeg、bmp、gif、png、tiff、eps、mp3、mp4、avi、mpg、wmv、RMVB、mov、3pg、swf、flv、rar、gz、tgz、zip、7z、cpp、c、java、asp、php、python、html、js、vdi、vmdk、vdx、ovf、qcow2、vmem、vswp、img、bak、back、cer、crt、pem、key、csr
  data_list.[N].exclude_directory
    string    **参数解释**:
    排除目录，选填
    **取值范围**:
    字符长度1-128
  data_list.[N].runtime_detection_status
    string    **参数解释**:
    是否运行时检测
    **取值范围**:
    包含如下2种，暂时只有关闭一种状态，为保留字段。
      - opened ：开启。
      - closed ：关闭。
  data_list.[N].runtime_detection_directory
    string    **参数解释**:
    运行时检测目录，现在为保留字段
    **取值范围**:
    字符长度1-128
  data_list.[N].count_associated_server
    integer    **参数解释**:
    关联server个数
    **取值范围**:
    取值范围0-2097152
  data_list.[N].operating_system
    string    **参数解释**:
    操作系统类型。
    - Linux
    - Windows
    **取值范围**:
    字符长度1-128
  data_list.[N].process_whitelist.[N].path
    string    **参数解释**:
    进程路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  data_list.[N].process_whitelist.[N].hash
    string    **参数解释**:
    进程hash
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  data_list.[N].default_policy
    integer    **参数解释**:
    是否为默认策略
    **取值范围**:
    包含如下2种。
      - 0 ：非默认策略。
      - 1 ：默认策略
  data_list.[N].ai_protection_status
    string    **参数解释**:
    是否开启AI勒索防护
    **取值范围**:
      - opened ：开启。
      - closed ：关闭。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "bait_protection_status": "opened",
      "count_associated_server": 0,
      "exclude_directory": "/opt",
      "operating_system": "Linux",
      "policy_id": "4117d16-074b-41ae-b7d7-9cc25ee258",
      "policy_name": "test",
      "protection_directory": "/dd",
      "protection_mode": "alarm_only",
      "protection_type": "docx",
      "runtime_detection_status": "closed"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
