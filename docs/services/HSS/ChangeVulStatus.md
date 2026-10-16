# ChangeVulStatus

修改漏洞的状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vulnerability/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --operate_type
    required    string    body    **参数解释**:
    对漏洞进行的处置操作类型
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - not_ignore：取消忽略
    - immediate_repair：修复
    - manual_repair：人工修复
    - verify：验证
    - add_to_whitelist：加入白名单
    
    **默认取值**:
    不涉及
  --backup_info_id
    optional    string    body    **参数解释**:
    本次漏洞处置对应的备份信息id，若不传该参数，则不进行备份
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --custom_backup_hosts.[N].backup_name
    optional    string    body    **参数解释**:
    备份名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --custom_backup_hosts.[N].host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --custom_backup_hosts.[N].vault_id
    optional    string    body    **参数解释**:
    存储库id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --data_list.[N].host_id_list.[N]
    optional    array<string>    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --data_list.[N].vul_id
    optional    string    body    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --host_data_list.[N].host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --host_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --remark
    optional    string    body    **参数解释**:
    本次处置操作的备注信息
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --select_type
    optional    string    body    **参数解释**:
    处置全部漏洞的类型
    **约束限制**:
    只有需要对全部漏洞进行处置时需要该参数
    **取值范围**:
    - all_vul：按照指定漏洞类型处置全部漏洞
    - all_host：处置全部主机的漏洞
    
    **默认取值**:
    不涉及
  --type
    optional    string    body    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：漏洞类型-linux漏洞
    - windows_vul：漏洞类型-windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
    
    **默认取值**:
    linux_vul
```

## 请求示例

1. 执行 `hcloud HSS ChangeVulStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeVulStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_info_id": "value",
    "custom_backup_hosts": [
      {
        "backup_name": "value",
        "host_id": "value",
        "vault_id": "value"
      }
    ],
    "data_list": [
      {
        "host_id_list": [
          {}
        ],
        "vul_id": "value"
      }
    ],
    "host_data_list": [
      {
        "host_id": "value",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "operate_type": "value",
    "remark": "value",
    "select_type": "value",
    "type": "value"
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
hcloud HSS ChangeVulStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
