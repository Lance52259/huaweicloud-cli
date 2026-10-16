# ListVulHostVuls

查询紧急修复/未完成修复漏洞列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/host-vulnerability/vulnerabilities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_value
    optional    string    query    **参数解释**:
    主机的资产重要性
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
  --group_name
    optional    string    query    **参数解释**:
    主机的所属服务器组
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --host_id_list
    optional    string    query    **参数解释**:
    主机id列表，多个主机id用英文逗号分隔
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-1850位
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    主机ip
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    主机名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --repair_type
    optional    string    query    **参数解释**:
    查询漏洞的修复紧急程度类型
    **约束限制**:
    不涉及
    **取值范围**:
    - need_urgent_repair：需要紧急修复的漏洞
    - unrepair：未完成修复的漏洞
    
    **默认取值**:
    不涉及
  --severity_level
    optional    string    query    **参数解释**:
    漏洞风险等级
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical: 紧急
    - High: 高
    - Medium: 中
    - Low: 低
    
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
    查询的漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
    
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

1. 执行 `hcloud HSS ListVulHostVuls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostVuls --skeleton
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
    "host_id_list": "value",
    "host_ip": "value",
    "host_name": "value",
    "label_list": "value",
    "limit": 1,
    "offset": 1,
    "repair_priority": "value",
    "repair_type": "value",
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ListVulHostVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].label_list.[N]
    array<string>    **参数解释**:
    漏洞标签
    **取值范围**:
    字符范围0-65534位
  data_list.[N].repair_priority
    string    **参数解释**:
    修复优先级
    **取值范围**:
    - Critical：紧急。
    - High：高。
    - Medium：中。
    - Low：低。
  data_list.[N].repair_success_num
    integer    **参数解释**:
    当前漏洞修复成功次数
    **取值范围**:
    最小值0，最大值1000000
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符范围0-64位
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符范围0-256位
  data_list.[N].cve_list.[N].cve_id
    string    **参数解释**:
    CVE ID
    **取值范围**:
    字符范围1-32位
  data_list.[N].cve_list.[N].cvss
    number    **参数解释**:
    CVSS分值
    **取值范围**:
    最小值0，最大值10
  data_list.[N].is_affected_business
    boolean    **参数解释**:
    是否影响业务
    **取值范围**:
    - true：是。
    - false：否。
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-64
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    字符长度0-128
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私网IP
    **取值范围**:
    字符长度0-128
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].asset_value
    string    **参数解释**:
    主机的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].status
    string    **参数解释**：
    漏洞状态
    **取值范围**：
    字符长度0-32位
  data_list.[N].first_scan_time
    integer    **参数解释**:
    首次扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].scan_time
    integer    **参数解释**:
    最近扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].disabled_operate_types.[N].operate_type
    string    **参数解释**:
    操作类型
    **取值范围**:
    - ignore: 忽略
    - not_ignore: 取消忽略
    - immediate_repair: 修复
    - manual_repair: 人工修复
    - verify: 验证
    - add_to_whitelist: 加入白名单
  data_list.[N].disabled_operate_types.[N].reason
    string    **参数解释**:
    不可进行操作的原因
    **取值范围**:
    字符范围0-512位
  total_num
    integer    **参数解释**：
    总数
    **取值范围**：
    最小值0，最大值100000000总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "important",
      "cve_list": [
        {
          "cve_id": "CVE-2023-2004",
          "cvss": 4.4
        }
      ],
      "first_scan_time": 1760002721597,
      "host_id": "bcxxxxad-6xxb-4xx4-8xxc-9127xxxxxxd7",
      "host_name": "ecs-30028218",
      "is_affected_business": true,
      "private_ip": "192.168.0.1",
      "repair_priority": "Low",
      "repair_success_num": 0,
      "scan_time": 1761372857693,
      "status": "vul_status_unfix",
      "vul_id": "UTSA-2023-001306",
      "vul_name": "【安全公告：UTSA-2023-001306】-【CVE-2023-2004】"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
