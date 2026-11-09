# ChangeVulStatus

修改漏洞的状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vulnerability/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ChangeVulStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeVulStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_info_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "custom_backup_hosts": [
      {
        "backup_name": "string",
        "host_id": "string",
        "vault_id": "string"
      }
    ],
    "data_list": [
      {
        "host_id_list": [
          {}
        ],
        "vul_id": "SUSE-SU-2022:2689-1"
      }
    ],
    "host_data_list": [
      {
        "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "operate_type": "ignore",
    "remark": "none",
    "select_type": "all_vul",
    "type": "string"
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
hcloud HSS ChangeVulStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
