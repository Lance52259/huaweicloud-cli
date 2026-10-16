# ExportBaselineSecurityCheckReport

从后端导出基线检测报告，生成Excel文件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/export`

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
  --export_headers.[N].[N]
    required    array<string>    body    **参数解释**
    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称，至少需要包含一组元素
    **约束限制**
    不涉及
    **取值范围**
    - ["host_id", "服务器ID"]
    - ["host_name", "服务器名称"]
    - ["host_public_ip", "弹性公网IP地址"]
    - ["host_private_ip", "私有IP地址"]
    - ["check_name", "基线名称"]
    - ["check_type", "基线类型"]
    - ["standard", "标准类型"]
    - ["executable_file_path", "路径"]
    - ["check_rule_name", "检查项"]
    - ["severity", "风险等级"]
    - ["status", "状态"]
    - ["check_rule_desc", "规则描述"]
    - ["audit", "审计描述"]
    - ["remediation", "修改建议"]
    - ["check_info_list", "检测用例信息"]
    - ["formatted_first_scan_time", "最新检测时间"]
    - ["tag","检查类型"]
    
    **默认取值**
    不涉及
  --category
    optional    string    body    **参数解释**：
    导出类型
    **约束限制**：
    不涉及
    **取值范围**：
    - risk-config : 基线配置检测
    - password-complexity : 口令复杂度检测
    - weak-password : 弱口令检测
    
    **默认取值**：
    risk-config
  --check_name
    optional    string    body    **参数解释**：
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    
    **默认取值**:
    不涉及
  --check_rule_name
    optional    string    body    **参数解释**
    检查项（检查规则）名称，支持模糊匹配
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-2048位
    **默认取值**
    不涉及
  --check_type
    optional    string    body    **参数解释**
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
  --cluster_id
    optional    string    body    **参数解释**
    集群ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-64位
    **默认取值**
    不涉及
  --export_size
    optional    integer    body    **参数解释**
    导出数据条数
    **约束限制**
    不涉及
    **取值范围** 
    取值 1 - 200000
    
    **默认取值**
    100000
  --group_id
    optional    string    body    **参数解释**：
    策略组id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-128位
    
    **默认取值**:
    不涉及
  --host_id
    optional    string    body    **参数解释**：
    主机ID，不赋值时，查租户所有主机
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    
    **默认取值**:
    不涉及
  --limit
    optional    integer    body    每页显示个数
  --offset
    optional    integer    body    偏移量：指定返回记录的开始位置
  --scan_result
    optional    string    body    **参数解释**：
    检查结果
    **约束限制**：
    不涉及
    **取值范围**
    - pass : 检查通过
    - failed : 检查未通过(已废弃)
    - unhandled: 未通过
    
    **默认取值**
    不涉及
  --severity
    optional    string    body    **参数解释**：
    风险等级
    **约束限制**：
    不涉及
    **取值范围**
    - Security: 无风险
    - Low : 低危
    - Medium : 中危
    - High: 高危
    
    **默认取值**
    不涉及
  --standard
    optional    string    body    **参数解释**：
    标准类型
    **约束限制**：
    不涉及
    **取值范围**：
    - cn_standard ： 等保合规标准
    - hw_standard ： 云安全实践标准
    - cis_standard ： 通用安全标准
    
    **默认取值**:
    不涉及
  --statistics_scan_result
    optional    string    body    **参数解释**
    统计结果类型，包含如下：
    **约束限制**
    不涉及
    **取值范围**
    - pass      : 已通过，表示查看主机全部通过的检查项
    - failed    : 未通过，表示查看主机全部未通过 & 全部未处理的检查项
    - processed : 已处理，表示查看主机存在未通过 & 未通过主机已全部处理(忽略、加白)的检查项
    
    **默认取值**
    不涉及
  --tag
    optional    string    body    **参数解释**
    基线检查项的类型
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ExportBaselineSecurityCheckReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportBaselineSecurityCheckReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "check_name": "value",
    "check_rule_name": "value",
    "check_type": "value",
    "cluster_id": "value",
    "export_headers": [
      {}
    ],
    "export_size": 1,
    "group_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "scan_result": "value",
    "severity": "value",
    "standard": "value",
    "statistics_scan_result": "value",
    "tag": "value"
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
hcloud HSS ExportBaselineSecurityCheckReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    任务ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "f2bead8f-xxxx-xxxx-xxxx-911c461dxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
