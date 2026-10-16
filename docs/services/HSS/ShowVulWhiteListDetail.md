# ShowVulWhiteListDetail

查询漏洞白名单详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/white-list/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**:
    漏洞白名单ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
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
```

## 请求示例

```bash
hcloud HSS ShowVulWhiteListDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**:
    白名单id
    **取值范围**:
    字符长度0-256
  vul_id
    string    **参数解释**:
    漏洞id
    **取值范围**:
    字符长度0-256
  vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256
  vul_type
    string    **参数解释**:
    漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
  cves.[N].cve_id
    string    **参数解释**:
    cve id
    **取值范围**:
    字符长度0-256
  cves.[N].cvss
    number    **参数解释**:
    cve的cvss评分
    **取值范围**:
    最小值0，最大值10
  rule_type
    string    **参数解释**:
    白名单规则类型
    **取值范围**:
    - all_host：白名单应用于全部主机
    - specific_host：白名单应用于指定主机
  hosts.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度0-128
  hosts.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-128
  description
    string    **参数解释**:
    白名单的描述信息
    **取值范围**:
    字符长度0-1000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cves": [
    {
      "cve_id": "CVE-2024-25629",
      "cvss": 4.4
    }
  ],
  "description": "description",
  "hosts": [
    {
      "host_id": "a987f9f5-85a1-4c79-b023-41188b5e1cb3",
      "host_name": "30074191-hss-勿动"
    }
  ],
  "id": "57d20b3f-154c-4f21-abf0-473b7426aead",
  "rule_type": "specific_host",
  "vul_id": "EulerOS-SA-2024-2900",
  "vul_name": "EulerOS-SA-2024-2900 c-ares security update",
  "vul_type": "linux_vul"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
