# ListVulHostHosts

查询主机视图下的主机漏洞信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/host/hosts`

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
  --asset_value
    optional    string    query    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**:
    - important ：重要资产
    - common    ：一般资产
    - test      ：测试资产
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
    集群id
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
  --group_name
    optional    string    query    **参数解释**:
    服务器组
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**:
    主机的处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：待处理
    - handled：已处理
    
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
  --host_name
    optional    string    query    **参数解释**:
    主机名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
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
  --private_ip
    optional    string    query    **参数解释**:
    主机私有ip
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    主机公有ip
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --severity_level
    optional    string    query    **参数解释**:
    主机风险等级
    **约束限制**:
    不涉及
    **取值范围**:
    - High：高危
    - Medium：中危
    - Low：低危
    - Security：安全
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    该漏洞状态包含的主机
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：忽略
    - vul_status_verified：验证中
    - vul_status_fixing：修复中
    - vul_status_fixed：修复完成
    - vul_status_reboot：修复成功待重启
    - vul_status_failed：修复失败
    - vul_status_fix_after_reboot：重启后再次修复
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulHostHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostHosts --skeleton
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
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "host_id_list": "value",
    "host_name": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severity_level": "value",
    "status": "value"
  }
}
```

```bash
hcloud HSS ListVulHostHosts --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度0-64位
  data_list.[N].agent_id
    string    **参数解释**:
    agent id
    **取值范围**:
    字符长度0-64位
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-64位
  data_list.[N].region_name
    string    **参数解释**:
    地域
    **取值范围**:
    字符长度0-32位
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网ip
    **取值范围**:
    字符长度0-128位
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私网ip
    **取值范围**:
    字符长度0-4096位
  data_list.[N].group_id
    string    **参数解释**:
    服务器组id
    **取值范围**:
    字符长度0-128位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].os_type
    string    **参数解释**:
    操作系统类型
    **取值范围**:
    - Linux ：Linux系统
    - Windows ：Windows系统
  data_list.[N].asset_value
    string    **参数解释**:
    资产重要性
    **取值范围**:
    字符长度0-32位
  data_list.[N].scan_time
    integer    **参数解释**:
    最近扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].severity_level
    string    **参数解释**:
    主机风险
    **取值范围**:
    字符长度0-32位
  data_list.[N].score
    integer    **参数解释**:
    主机风险分数
    **取值范围**:
    最小值0，最大值100
  data_list.[N].version
    string    **参数解释**:
    主机配额
    **取值范围**:
    字符长度0-64位
  data_list.[N].handle_status
    string    **参数解释**:
    主机配额
    **取值范围**:
    - unhandled：待处理
    - handled：已处理
  data_list.[N].vul_num_with_repair_priority_list.[N].repair_priority
    string    **参数解释**:
    漏洞修复优先级
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_num_with_repair_priority_list.[N].vul_num
    integer    **参数解释**:
    该优先级下的漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].vul_ids_info.linux_vul_id_list.[N]
    array<string>    **参数解释**:
    Linux漏洞id
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_ids_info.windows_vul_id_list.[N]
    array<string>    **参数解释**:
    Windows漏洞id
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_ids_info.webcms_vul_id_list.[N]
    array<string>    **参数解释**:
    Web-CMS漏洞id
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_ids_info.app_vul_id_list.[N]
    array<string>    **参数解释**:
    应用漏洞id
    **取值范围**:
    字符长度0-64位
  data_list.[N].vul_ids_info.urgent_vul_id_list.[N]
    array<string>    **参数解释**:
    应急漏洞id
    **取值范围**:
    字符长度0-64位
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
      "agent_id": "5388b0d5f5c631e0584cbaad9d2e55ab77f1460fe9d9ffc90cfe578354411717",
      "asset_value": "common",
      "handle_status": "unhandled",
      "host_id": "17300e07-da2a-4d74-87c5-b6fad8a18704",
      "host_name": "ecs-00896674",
      "os_type": "Linux",
      "private_ip": "192.168.0.217",
      "public_ip": "100.93.7.22",
      "region_name": "cn-north-7",
      "scan_time": 176153356425,
      "score": 73,
      "severity_level": "Medium",
      "version": "hss.version.premium",
      "vul_ids_info": {
        "app_vul_id_list": [
          "HCVD-APP-CVE-2025-24813"
        ],
        "linux_vul_id_list": [
          "EulerOS-SA-2025-1049",
          "EulerOS-SA-2025-1053",
          "EulerOS-SA-2025-1054",
          "EulerOS-SA-2025-1057"
        ],
        "urgent_vul_id_list": [
          "URGENT-CVE-2021-44228"
        ],
        "webcms_vul_id_list": [
          "HCVD-WEBCMS-2025-111111"
        ],
        "windows_vul_id_list": [
          "KB5053594"
        ]
      },
      "vul_num_with_repair_priority_list": [
        {
          "repair_priority": "Critical",
          "vul_num": 0
        },
        {
          "repair_priority": "High",
          "vul_num": 4
        },
        {
          "repair_priority": "Medium",
          "vul_num": 12
        },
        {
          "repair_priority": "Low",
          "vul_num": 3
        }
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
