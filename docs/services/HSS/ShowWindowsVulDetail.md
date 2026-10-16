# ShowWindowsVulDetail

查询windows漏洞基本信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/windows-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vul_id
    required    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --cve_id
    optional    string    query    **参数解释**:
    漏洞cve编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --handle_status
    optional    string    query    **参数解释**:
    漏洞处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - handled : 已处理
    - unhandled : 未处理
    
    **默认取值**:
    不涉及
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
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ShowWindowsVulDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowWindowsVulDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cve_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ShowWindowsVulDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    数据总条数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].cve_id
    string    **参数解释**:
    CVE ID
    **取值范围**:
    字符范围1-32位
  data_list.[N].cve_name
    string    **参数解释**:
    cve漏洞名称
    **取值范围**:
    字符范围0-512位
  data_list.[N].cvss_version
    string    **参数解释**:
    cvss评分版本
    **取值范围**:
    字符范围0-32位
  data_list.[N].cvss_vector
    string    **参数解释**:
    攻击矢量
    **取值范围**:
    字符范围0-128位
  data_list.[N].cve_solution
    string    **参数解释**:
    cve修复建议
    **取值范围**:
    字符范围0-128位
  data_list.[N].cve_affect
    string    **参数解释**:
    cve漏洞危害
    **取值范围**:
    字符范围0-128位
  data_list.[N].cve_affect_description
    string    **参数解释**:
    cve漏洞危害的描述信息
    **取值范围**:
    字符范围0-4096位
  data_list.[N].cve_type
    string    **参数解释**:
    cve漏洞类型
    **取值范围**:
    字符范围0-128位
  data_list.[N].cve_type_description
    string    **参数解释**:
    cve漏洞类型的描述信息
    **取值范围**:
    字符范围0-4096位
  data_list.[N].cve_level
    string    **参数解释**:
    危险程度
    **取值范围**:
    - Low：低危险程度
    - Medium：中危险程度
    - High：高危险程度
  data_list.[N].cvss
    number    **参数解释**:
    cvss评分
    **取值范围**:
    最小值0，最大值10
  data_list.[N].public_time
    integer    **参数解释**:
    漏洞披露时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].description
    string    **参数解释**:
    cve漏洞描述
    **取值范围**:
    字符范围0-65535位
  data_list.[N].hosts_num.important
    integer    **参数解释**:
    重要主机数量
    **取值范围**:
    取值0-10000
  data_list.[N].hosts_num.common
    integer    **参数解释**:
    一般主机数量
    **取值范围**:
    取值0-10000
  data_list.[N].hosts_num.test
    integer    **参数解释**:
    测试主机数量
    **取值范围**:
    取值0-10000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cve_affect": "远程受限命令执行(RLCE)",
      "cve_affect_description": "攻击者可以通过远程的方式，执行限定范围的系统命令。该命令可能是被二次包装的命令，只能执行指定的受限命令;或者执行命令的用户权限不足，只能执行限定命令。",
      "cve_id": "CVE-2020-26144",
      "cve_level": "Medium",
      "cve_name": "输入验证不当漏洞",
      "cve_solution": "官方已发布了一个修复补丁，请立即访问官网链接。",
      "cve_type": "输入验证不当",
      "cve_type_description": "程序在接收输入的数据时，未检查或错误地检查功能逻辑层面要求的数据完整性、正确性和有效性（例如：值的有效范围限定、参数位置、参数存在与否、语法格式、相同重复内容的一致性检查等等），导致无法确保输入的数据在代码内处理或与其他组件通信时是有效的、安全的。",
      "cvss": 6.5,
      "cvss_vector": "CVSS:3.1/AV:A/AC:L/PR:N/UI:N/S:U/C:N/I:H/A:N",
      "cvss_version": "3.1",
      "description": "软件存在输入验证错误漏洞",
      "hosts_num": {
        "common": 5,
        "important": 0,
        "test": 0
      },
      "public_time": 1620732784000
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
