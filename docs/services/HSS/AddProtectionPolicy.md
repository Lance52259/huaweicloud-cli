# AddProtectionPolicy

添加防护策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ransomware/protection/policy`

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
  --operating_system
    required    string    body    操作系统，包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
  --policy_name
    required    string    body    策略名称
  --protection_directory
    required    string    body    防护目录，多个目录请用英文分号隔开，最多支持填写20个防护目录
  --protection_mode
    required    string    body    防护动作，包含如下2种。
      - alarm_and_isolation ：告警并自动隔离。
      - alarm_only ：仅告警。
  --protection_type
    required    string    body    **参数解释**:
    需要防护的文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    txt、csv、rtf、doc、docx、xls、xlsx、ppt、pptx、pdf、xml、json、sql、mdf、dbf、ldf、db、myd、wdb、si、cfs、cfe、fnm、fdx、fdt、tvx、tvf、tvd、tim、nvd、nvm、dvd、dvm、jpeg、bmp、gif、png、tiff、eps、mp3、mp4、avi、mpg、wmv、RMVB、mov、3pg、swf、flv、rar、gz、tgz、zip、7z、cpp、c、java、asp、php、python、html、js、vdi、vmdk、vdx、ovf、qcow2、vmem、vswp、img、bak、back、cer、crt、pem、key、csr
    **默认取值**:
    不涉及
  --ai_protection_status
    optional    string    body    **参数解释**:
    是否开启AI勒索防护
    **约束限制**:
    不涉及
    **取值范围**:
    包含两种：
      - opened ：开启。
      - closed ：关闭。
    **默认取值**:
    closed
  --deploy_mode
    optional    string    body    是否开启动态诱饵，包含如下2种，默认为关闭防护动态诱饵防护。
      - opened ：开启。
      - closed ：关闭。
  --exclude_directory
    optional    string    body    排除目录(选填)，多个目录请用英文分号隔开，最多支持填写20个排除目录
  --process_whitelist.[N].hash
    optional    string    body    **参数解释**:
    进程hash
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --process_whitelist.[N].path
    optional    string    body    **参数解释**:
    进程路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS AddProtectionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddProtectionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ai_protection_status": "value",
    "deploy_mode": "value",
    "exclude_directory": "value",
    "operating_system": "value",
    "policy_name": "value",
    "process_whitelist": [
      {
        "hash": "value",
        "path": "value"
      }
    ],
    "protection_directory": "value",
    "protection_mode": "value",
    "protection_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
