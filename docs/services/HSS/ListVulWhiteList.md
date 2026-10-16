# ListVulWhiteList

查询漏洞白名单列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/white-lists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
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
  --vul_name
    optional    string    query    **参数解释**:
    漏洞名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --vul_type
    optional    string    query    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulWhiteList --skeleton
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
    "vul_name": "value",
    "vul_type": "value"
  }
}
```

```bash
hcloud HSS ListVulWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].id
    string    **参数解释**:
    白名单id
    **取值范围**:
    字符长度0-256
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞id
    **取值范围**:
    字符长度0-256
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256
  data_list.[N].vul_type
    string    **参数解释**:
    漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
  data_list.[N].cves.[N].cve_id
    string    **参数解释**:
    cve id
    **取值范围**:
    字符长度0-256
  data_list.[N].cves.[N].cvss
    number    **参数解释**:
    cve的cvss评分
    **取值范围**:
    最小值0，最大值10
  data_list.[N].rule_type
    string    **参数解释**:
    白名单规则类型
    **取值范围**:
    - all_host：白名单应用于全部主机
    - specific_host：白名单应用于指定主机
  data_list.[N].hosts.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度0-128
  data_list.[N].hosts.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-128
  data_list.[N].description
    string    **参数解释**:
    白名单的描述信息
    **取值范围**:
    字符长度0-1000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cves": [
        {
          "cve_id": "CVE-2020-27068",
          "cvss": 9.8
        },
        {
          "cve_id": "CVE-2020-36322",
          "cvss": 5.5
        },
        {
          "cve_id": "CVE-2020-36386",
          "cvss": 7.1
        }
      ],
      "description": "",
      "hosts": [
        {
          "host_id": "host_id",
          "host_name": "host_name"
        },
        {
          "host_id": "host_id",
          "host_name": "ecs-ubuntu-abc123"
        }
      ],
      "id": "576a1dac-d3ba-4aa6-8725-3eb2ca83172e",
      "rule_type": "specific_host",
      "vul_id": "EulerOS-SA-2022-1171",
      "vul_name": "EulerOS-SA-2022-1171 Important: kernel security update",
      "vul_type": "linux_vul"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
