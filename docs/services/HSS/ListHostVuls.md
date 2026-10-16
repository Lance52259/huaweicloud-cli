# ListHostVuls

查询单台服务器漏洞信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/host/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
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
  --excluded_label_list
    optional    string    query    **参数解释**:
    反选漏洞标签（多个标签之间用逗号连接）
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**:
    漏洞当前的处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理
    - handled：已处理
    
    **默认取值**:
    不涉及
  --is_affect_business
    optional    boolean    query    **参数解释**:
    是否影响业务
    **约束限制**:
    不涉及
    **取值范围**:
    - true：影响业务
    - false：不影响业务
    
    **默认取值**:
    不涉及
  --label_list
    optional    string    query    **参数解释**:
    漏洞标签（多个标签之间用逗号连接）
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
  --severity_level
    optional    string    query    **参数解释**:
    危险程度（风险等级）
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
    
    可用逗号连接作为多选
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    漏洞当前的漏洞状态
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
    linux_vul：linux漏洞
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

1. 执行 `hcloud HSS ListHostVuls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostVuls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "excluded_label_list": "value",
    "handle_status": "value",
    "is_affect_business": true,
    "label_list": "value",
    "limit": 1,
    "offset": 1,
    "repair_priority": "value",
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ListHostVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    服务器上的漏洞总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符范围0-256位
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符范围0-64位
  data_list.[N].label_list.[N]
    array<string>    **参数解释**:
    漏洞标签
    **取值范围**:
    字符范围0-65534位
  data_list.[N].repair_necessity
    string    **参数解释**:
    修复紧急度
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].scan_time
    integer    **参数解释**:
    最近扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].type
    string    **参数解释**:
    漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
  data_list.[N].app_list.[N].app_name
    string    **参数解释**:
    软件名称
    **取值范围**:
    字符范围0-256位
  data_list.[N].app_list.[N].app_version
    string    **参数解释**:
    软件版本
    **取值范围**:
    字符范围0-256位
  data_list.[N].app_list.[N].upgrade_version
    string    **参数解释**:
    修复漏洞软件需要升级到的版本
    **取值范围**:
    字符范围0-256位
  data_list.[N].app_list.[N].app_path
    string    **参数解释**:
    应用软件的路径（只有应用漏洞有该字段）
    **取值范围**:
    字符范围1-512位
  data_list.[N].severity_level
    string    **参数解释**:
    危险程度
    **取值范围**:
    - Critical : 漏洞cvss评分大于等于9；对应控制台页面的高危
    - High     : 漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium   : 漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low      : 漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].solution_detail
    string    **参数解释**:
    解决方案
    **取值范围**:
    字符范围0-65534位
  data_list.[N].url
    string    **参数解释**:
    URL链接
    **取值范围**:
    字符范围0-2048位
  data_list.[N].description
    string    **参数解释**:
    漏洞描述
    **取值范围**:
    字符范围0-65534位
  data_list.[N].repair_cmd
    string    **参数解释**:
    修复命令行
    **取值范围**:
    字符范围1-256位
  data_list.[N].status
    string    **参数解释**:
    漏洞状态
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    - vul_status_verified：验证中
    - vul_status_fixing：修复中
    - vul_status_fixed：修复成功
    - vul_status_reboot：修复成功待重启
    - vul_status_failed：修复失败
    - vul_status_fix_after_reboot：请重启主机再次修复
  data_list.[N].repair_success_num
    integer    **参数解释**:
    HSS全网修复该漏洞的次数
    **取值范围**:
    最小值0，最大值1000000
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
  data_list.[N].is_affect_business
    boolean    **参数解释**:
    是否影响业务
    **取值范围**:
    - true  : 影响业务
    - false : 不影响业务
  data_list.[N].first_scan_time
    integer    **参数解释**:
    首次扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].app_name
    string    **参数解释**:
    软件名称（应用漏洞、应急漏洞）
    **取值范围**:
    字符长度0-256位
  data_list.[N].app_path
    string    **参数解释**:
    应用漏洞软件路径
    **取值范围**:
    字符长度0-512位
  data_list.[N].version
    string    **参数解释**:
    主机配额
    **取值范围**:
    字符长度0-128位
  data_list.[N].support_restore
    boolean    **参数解释**:
    是否可以回滚到修复漏洞时创建的备份
    **取值范围**:
    - true  : 可以回滚
    - false : 不可以回滚
  data_list.[N].disabled_operate_types.[N].operate_type
    string    **参数解释**:
    操作类型
    **取值范围**:
    - ignore           : 忽略
    - not_ignore       : 取消忽略
    - immediate_repair : 修复
    - manual_repair    : 人工修复
    - verify           : 验证
    - add_to_whitelist : 加入白名单
  data_list.[N].disabled_operate_types.[N].reason
    string    **参数解释**:
    不可进行操作的原因
    **取值范围**:
    字符范围0-512位
  data_list.[N].repair_priority
    string    **参数解释**:
    修复优先级
    **取值范围**:
    - Critical : 紧急
    - High     : 高
    - Medium   : 中
    - Low      : 低
  data_list.[N].software_version
    string    **参数解释**:
    linux当前及修复软件信息
    **取值范围**:
    字符长度1-2048位
  data_list.[N].backup_name
    string    **参数解释**:
    备份名称
    **取值范围**:
    字符长度1-2048位
  data_list.[N].failed_reason
    string    **参数解释**:
    修复失败原因
    **取值范围**:
    字符长度1-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_list": [
        {
          "app_name": "Apache Log4j API(Apache Log4j API)",
          "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
          "app_version": "2.8.2",
          "upgrade_version": "2.8.3"
        },
        {
          "app_name": "Apache Log4j Core(Apache Log4j Core)",
          "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
          "app_version": "2.8.2",
          "upgrade_version": "2.8.3"
        }
      ],
      "app_name": "Apache Log4j API(Apache Log4j API)",
      "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
      "cve_list": [
        {
          "cve_id": "CVE-2021-45046",
          "cvss": 9
        }
      ],
      "description": "发现在某些非默认配置中， Apache Log4j 2.15.0中针对CVE-2021-44228的修复不完整。当日志记录配置使用具有上下文查找（例如$${ctx:loginId}）或线程上下文映射模式（%X, %mdc或%MDC）使用JNDI查找模式构建恶意输入数据，从而在某些环境中导致信息泄漏和远程代码执行。Log4j 2.16.0 (Java 8)和2.12.2 (Java 7)通过删除对消息查找模式的支持并在默认情况下禁用JNDI功能来修复此问题。",
      "disabled_operate_types": [
        {
          "operate_type": "immediate_repair",
          "reason": "cce机器的内核漏洞不支持自动修复"
        }
      ],
      "first_scan_time": 1688956612533,
      "is_affect_business": true,
      "label_list": [],
      "repair_cmd": "yum update tcpdump",
      "repair_necessity": "Critical",
      "repair_success_num": 3,
      "scan_time": 1690469489713,
      "severity_level": "Critical",
      "solution_detail": "针对该漏洞的官方修复建议已发布，您可单击链接按照建议进行修复：\nhttps://logging.apache.org/log4j/2.x/security.html\n针对该漏洞的补丁可参考：\nhttps://www.oracle.com/security-alerts/cpujan2022.html\n针对该漏洞的非官方修复建议可参考：\nhttp://www.openwall.com/lists/oss-security/2021/12/14/4\nhttps://www.intel.com/content/www/us/en/security-center/advisory/intel-sa-00646.html\nhttps://tools.cisco.com/security/center/content/CiscoSecurityAdvisory/cisco-sa-apache-log4j-qRuKNEbd\nhttp://www.openwall.com/lists/oss-security/2021/12/15/3\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-661247.pdf\nhttps://www.kb.cert.org/vuls/id/930724\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-714170.pdf\nhttps://www.debian.org/security/2021/dsa-5022\nhttps://www.oracle.com/security-alerts/alert-cve-2021-44228.html\nhttps://psirt.global.sonicwall.com/vuln-detail/SNWLID-2021-0032\nhttp://www.openwall.com/lists/oss-security/2021/12/18/1\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-397453.pdf\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-479842.pdf\nhttps://lists.fedoraproject.org/archives/list/package-announce@lists.fedoraproject.org/message/EOKPQGV24RRBBI4TBZUDQMM4MEH7MXCY/\nhttps://lists.fedoraproject.org/archives/list/package-announce@lists.fedoraproject.org/message/SIG7FZULMNK2XF6FZRU4VWYDQXNMUGAJ/\n针对该漏洞的漏洞利用/POC已曝光，可参考下方链接进行验证：\nhttps://github.com/X1pe0/Log4J-Scan-Win\nhttps://github.com/cckuailong/Log4j_CVE-2021-45046\nhttps://github.com/BobTheShoplifter/CVE-2021-45046-Info\nhttps://github.com/tejas-nagchandi/CVE-2021-45046\nhttps://github.com/pravin-pp/log4j2-CVE-2021-45046\nhttps://github.com/mergebase/log4j-samples\nhttps://github.com/lukepasek/log4jjndilookupremove\nhttps://github.com/ludy-dev/cve-2021-45046\nhttps://github.com/lijiejie/log4j2_vul_local_scanner\nhttps://github.com/CaptanMoss/Log4Shell-Sandbox-Signature\nhttps://github.com/taise-hub/log4j-poc",
      "status": "vul_status_unfix",
      "support_restore": true,
      "type": "app_vul",
      "url": "[\"https://www.oracle.com/security-alerts/cpujan2022.html\"]",
      "version": "hss.version.wtp",
      "vul_id": "HCVD-APP-CVE-2021-45046",
      "vul_name": "CVE-2021-45046"
    }
  ],
  "total_num": 31
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
