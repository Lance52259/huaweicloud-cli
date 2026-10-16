# ListVulnerabilities

查询漏洞列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_value
    optional    string    query    **参数解释**:
    存在漏洞主机的资产重要性
    **约束限制**:
    不涉及
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  --cve_id
    optional    string    query    **参数解释**:
    漏洞cve编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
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
  --group_name
    optional    string    query    **参数解释**:
    存在漏洞主机的所属服务器组
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**:
    漏洞的处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --label_list
    optional    string    query    **参数解释**:
    漏洞标签
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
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
  --node_type
    optional    string    query    **参数解释**:
    节点类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cce：cce节点
    - not_cce：非cce节点
    字符长度0-256位
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --repair_priority
    optional    string    query    **参数解释**:
    漏洞修复优先级
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical：紧急
    - High：高
    - Medium：中
    - Low：低
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    漏洞状态
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    - vul_status_verified：验证中
    - vul_status_fixing：修复中
    - vul_status_fixed：修复成功
    - vul_status_reboot：修复成功待重启
    - vul_status_failed：修复失败
    - vul_status_fix_after_reboot：请重启主机再次修复
    
    **默认取值**:
    不涉及
  --type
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
    linux_vul，默认查询linux漏洞
  --vul_id
    optional    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --vul_name
    optional    string    query    **参数解释**:
    漏洞名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulnerabilities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "cve_id": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "label_list": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ListVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    漏洞总数
    **取值范围**:
    取值0-2147483647
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].label_list.[N]
    array<string>    **参数解释**:
    漏洞标签
    **取值范围**:
    字符长度0-65534位
  data_list.[N].repair_necessity
    string    **参数解释**:
    漏洞修复的必要性
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].severity_level
    string    **参数解释**:
    漏洞风险级别
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].host_num
    integer    **参数解释**:
    受影响服务器台数
    **取值范围**:
    取值0-2147483647
  data_list.[N].unhandle_host_num
    integer    **参数解释**:
    未处理主机台数：除已忽略和已修复的主机数量
    **取值范围**:
    取值0-2147483647
  data_list.[N].scan_time
    integer    **参数解释**:
    最近扫描时间，时间戳单位：毫秒
    **取值范围**:
    取值0-9223372036854775807
  data_list.[N].solution_detail
    string    **参数解释**:
    修复漏洞的指导意见
    **取值范围**:
    字符长度0-65534位
  data_list.[N].url
    string    **参数解释**:
    URL链接
    **取值范围**:
    字符长度0-2083位
  data_list.[N].description
    string    **参数解释**:
    漏洞描述
    **取值范围**:
    字符长度0-65534位
  data_list.[N].type
    string    **参数解释**:
    漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
  data_list.[N].host_id_list.[N]
    array<string>    **参数解释**:
    可处置该漏洞的主机ID
    **取值范围**:
    字符长度0-128位
  data_list.[N].cve_list.[N].cve_id
    string    **参数解释**:
    CVE ID
    **取值范围**:
    字符长度0-32位
  data_list.[N].cve_list.[N].cvss
    number    **参数解释**:
    CVSS分值
    **取值范围**:
    取值0-10
  data_list.[N].patch_url
    string    **参数解释**:
    补丁地址
    **取值范围**:
    字符长度0-512位
  data_list.[N].repair_priority
    string    **参数解释**:
    修复优先级
    **取值范围**:
    - Critical：紧急
    - High：高
    - Medium：中
    - Low：低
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
  data_list.[N].repair_success_num
    integer    **参数解释**:
    修复成功次数
    **取值范围**:
    取值0-1000000
  data_list.[N].fixed_num
    integer    **参数解释**:
    修复数量
    **取值范围**:
    取值0-1000000
  data_list.[N].ignored_num
    integer    **参数解释**:
    忽略数量
    **取值范围**:
    取值0-1000000
  data_list.[N].verify_num
    integer    **参数解释**:
    验证数量
    **取值范围**:
    取值0-1000000
  data_list.[N].repair_priority_list.[N].repair_priority
    string    **参数解释**:
    修复优先级
    **取值范围**:
    - Critical：紧急
    - High：高
    - Medium：中
    - Low：低
  data_list.[N].repair_priority_list.[N].host_num
    integer    **参数解释**:
    当前修复优先级对应的主机数量
    **取值范围**:
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "description": "It was discovered that FreeType did not correctly handle certain malformed font files. If a user were tricked into using a specially crafted font file, a remote attacker could cause FreeType to crash, or possibly execute arbitrary code.",
      "host_id_list": [
        "caa958ad-a481-4d46-b51e-6861b8864515"
      ],
      "host_num": 1,
      "repair_necessity": "Critical",
      "repair_priority_list": [
        {
          "host_num": 0,
          "repair_priority": "Critical"
        },
        {
          "host_num": 0,
          "repair_priority": "High"
        },
        {
          "host_num": 1,
          "repair_priority": "Medium"
        },
        {
          "host_num": 0,
          "repair_priority": "Low"
        }
      ],
      "scan_time": 1661752185836,
      "severity_level": "Critical",
      "solution_detail": "To upgrade the affected software",
      "type": "linux_vul",
      "unhandle_host_num": 0,
      "url": "https://ubuntu.com/security/CVE-2022-27405",
      "vul_id": "USN-5528-1",
      "vul_name": "USN-5528-1: FreeType vulnerabilities"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
