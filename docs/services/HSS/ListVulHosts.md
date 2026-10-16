# ListVulHosts

查询单个漏洞影响的云服务器信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释**:
    查询的漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul   : linux漏洞
    - windows_vul : windows漏洞
    - web_cms     : Web-CMS漏洞
    - app_vul     : 应用漏洞
    - urgent_vul  : 应急漏洞
    
    **默认取值**:
    不涉及
  --vul_id
    required    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符范围0-64
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**:
    - important : 重要
    - common    : 一般
    - test      : 测试
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
     集群id
    **约束限制**:
    不涉及
    **取值范围**:
    长度范围1-64位
    **默认取值**:
    不涉及
  --cluster_name
    optional    string    query    **参数解释**:
    集群名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64。
    **默认取值**:
    不涉及
  --container_name
    optional    string    query    **参数解释**:
    容器名称（容器场景生效）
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
  --group_name
    optional    string    query    **参数解释**:
    服务器组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符范围0-256位
    
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**:
    漏洞当前的处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled : 未处理
    - handled   : 已处理
    
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
  --is_container
    optional    boolean    query    **参数解释**:
    是否是容器场景
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是容器场景
    - false：不是容器场景
    
    **默认取值**:
    false
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --max_scan_time
    optional    integer    query    **参数解释**：
    扫描任务开始时间的最大值（容器场景生效）
    **约束限制**:
    不涉及
    **取值范围**：
    最小值0，最大值2^63-1
    **默认取值**:
    不涉及
  --min_scan_time
    optional    integer    query    **参数解释**：
    扫描任务开始时间的最小值（容器场景生效）
    **约束限制**:
    不涉及
    **取值范围**：
    最小值0，最大值2^63-1
    **默认取值**:
    不涉及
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
    修复优先级
    **约束限制**:
    不涉及
    **取值范围**:
    - Critical：紧急
    - High：高危
    - Medium：中危
    - Low：低危
    
    可用逗号连接作为多选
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
    - vul_status_unfix            : 未处理
    - vul_status_ignored          : 已忽略
    - vul_status_verified         : 验证中
    - vul_status_fixing           : 修复中
    - vul_status_fixed            : 修复成功
    - vul_status_reboot           : 修复成功待重启
    - vul_status_failed           : 修复失败
    - vul_status_fix_after_reboot : 请重启主机再次修复
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "host_ip": "value",
    "host_name": "value",
    "is_affect_business": true,
    "is_container": true,
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    受影响的云服务器总数
    **取值范围**:
    最小值0，最大值10000
  data_list.[N].host_id
    string    **参数解释**:
    受漏洞影响的服务器id
    **取值范围**:
    字符范围1-128位
  data_list.[N].agent_id
    string    **参数解释**:
    主机对应的agent id
    **取值范围**:
    字符范围1-128位
  data_list.[N].repair_necessity
    string    **参数解释**:
    修复紧急度
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].severity_level
    string    **参数解释**:
    危险程度
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].host_name
    string    **参数解释**:
    受影响主机名称
    **取值范围**:
    字符范围1-256位
  data_list.[N].host_ip
    string    **参数解释**:
    受影响主机ip
    **取值范围**:
    字符范围1-256位
  data_list.[N].cve_num
    integer    **参数解释**:
    漏洞cve总数
    **取值范围**:
    最小值0，最大值10000
  data_list.[N].cve_id_list.[N]
    array<string>    **参数解释**:
    漏洞对应的cve id
    **取值范围**:
    字符范围1-64位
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
  data_list.[N].remark
    string    **参数解释**:
    处置备注
    **取值范围**:
    字符长度1-65535位
  data_list.[N].repair_cmd
    string    **参数解释**:
    修复漏洞需要执行的命令行（只有Linux漏洞有该字段）
    **取值范围**:
    字符范围1-256位
  data_list.[N].version
    string    **参数解释**:
    主机绑定的配额版本
    **取值范围**:
    字符范围1-128位
  data_list.[N].app_path
    string    **参数解释**:
    应用软件的路径（只有应用漏洞有该字段）
    **取值范围**:
    字符范围1-512位
  data_list.[N].is_affect_business
    boolean    **参数解释**:
    是否影响业务
    **取值范围**:
    - true  : 影响业务
    - false : 不影响业务
  data_list.[N].asset_value
    string    **参数解释**:
    资产重要性
    **取值范围**:
    - important : 重要资产
    - common    : 一般资产
    - test      : 测试资产
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私网ip
    **取值范围**:
    字符范围0-128位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符范围0-256位
  data_list.[N].group_id
    string    **参数解释**:
    服务器组id
    **取值范围**:
    字符范围0-128位
  data_list.[N].os_type
    string    **参数解释**:
    操作系统类型
    **取值范围**:
    - Linux ：linux系统
    - Windows：windows系统
  data_list.[N].os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].os_version
    string    **参数解释**:
    操作系统版本
    **取值范围**:
    字符长度1-255位
  data_list.[N].os_kernel
    string    **参数解释**:
    操作系统内核
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_status
    string    **参数解释**:
    主机状态
    **取值范围**:
    - ACTIVE：正在运行。
    - SHUTOFF：关机。
    - BUILDING：创建中。
    - ERROR：故障。
    **默认取值**:
    不涉及
  data_list.[N].first_scan_time
    integer    **参数解释**:
    首次扫描时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].scan_time
    integer    **参数解释**:
    扫描时间，时间戳单位：毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].failed_reason
    string    **参数解释**:
    修复失败原因
    **取值范围**:
    字符长度1-65535位
  data_list.[N].support_restore
    boolean    **参数解释**:
    是否可以回滚到修复漏洞时创建的备份
    **取值范围**:
    - true  : 可以回滚
    - false : 不可以回滚
  data_list.[N].backup_name
    string    **参数解释**:
    备份名称
    **取值范围**:
    字符长度1-2048位
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    - installed：已安装。
    - not_installed：未安装。
    - online：在线。
    - offline：离线。
    - install_failed：安装失败。
    - installing：安装中。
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
  data_list.[N].node_type
    string    **参数解释**:
    节点类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cce：cce节点
    - not_cce：非cce节点
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "agent_status": "online",
      "app_path": "/root/apache-tomcat-8.5.15/bin/bootstrap.jar",
      "asset_value": "common",
      "backup_name": "test",
      "cve_id_list": [
        "CVE-2022-1664"
      ],
      "cve_num": 1,
      "disabled_operate_types": [
        {
          "operate_type": "immediate_repair",
          "reason": "cce机器的内核漏洞不支持自动修复"
        }
      ],
      "failed_reason": "test",
      "first_scan_time": 1781536920340,
      "group_id": "d9327506-5282-3017-9077-e385eacca1af",
      "group_name": "test",
      "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_ip": "xxx.xxx.xxx.xxx",
      "host_name": "ecs",
      "host_status": "ACTIVE",
      "is_affect_business": false,
      "node_type": "not_cce",
      "os_kernel": "3.10.0-514.44.5.10.h254.x86_64",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "os_version": "2.3",
      "private_ip": "192.168.0.25",
      "repair_cmd": "zypper update update-alternatives",
      "repair_priority": "Critical",
      "scan_time": 1784040352038,
      "severity_level": "Critical",
      "status": "vul_status_ignored",
      "support_restore": true,
      "version": "hss.version.enterprise"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
