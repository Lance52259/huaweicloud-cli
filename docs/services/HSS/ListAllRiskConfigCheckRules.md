# ListAllRiskConfigCheckRules

查询指定策略组的检查项列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/risk-config/check-rules`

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
  --check_rule_name
    optional    string    query    **参数解释**
    检查项（检查规则）名称，支持模糊匹配
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-2048位
    **默认取值**
    不涉及
  --check_type
    optional    string    query    **参数解释**
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
  --cluster_id
    optional    string    query    **参数解释**
    集群ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-64位
    **默认取值**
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
  --policy_group_id
    optional    string    query    **参数解释**
    策略组ID，不赋值时，查租户所有主机，host_id存在时，此值无效
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    **默认取值**
    不涉及
  --severity
    optional    string    query    **参数解释**
    风险等级
    **约束限制**
    不涉及
    **取值范围**
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：危急
    **默认取值**
    不涉及
  --standard
    optional    string    query    **参数解释**
    标准类型
    **约束限制**
    不涉及
    **取值范围**
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
    - cis_standard：通用安全标准
    
    **默认取值**
    不涉及
  --statistics_flag
    optional    boolean    query    **参数解释**
    是否从统计维度展示数据
    **约束限制**
    不涉及
    **取值范围**
    - false : 不从统计维度展示
    - true  : 从统计维度展示
    
    **默认取值**
    false
  --statistics_scan_result
    optional    string    query    **参数解释**
    统计结果类型
    **约束限制**
    不涉及
    **取值范围**
    - pass：已通过，表示查看主机全部通过的检查项
    - failed：未通过，表示查看主机全部未通过 & 全部未处理的检查项
    - processed：已处理，表示查看主机存在未通过 & 未通过主机已全部处理(忽略、加白)的检查项
    
    **默认取值**
    不涉及
  --tag
    optional    string    query    **参数解释**
    基线检查项的类型
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAllRiskConfigCheckRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAllRiskConfigCheckRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "check_type": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "severity": "value",
    "standard": "value",
    "statistics_flag": true,
    "statistics_scan_result": "value",
    "tag": "value"
  }
}
```

```bash
hcloud HSS ListAllRiskConfigCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    风险总数
    **取值范围**
    取值0-200000
  pass_num
    integer    **参数解释**
    已通过检查项数量
    **取值范围**
    取值0-200000
  failed_num
    integer    **参数解释**
    未通过检查项数量
    **取值范围**
    取值0-200000
  processed_num
    integer    **参数解释**
    已处理检查项数量
    **取值范围**
    取值0-200000
  data_list.[N].tag
    string    **参数解释**
    基线检查项的类型
    **取值范围**
    字符长度0-256位
  data_list.[N].check_rule_name
    string    **参数解释**
    检查项（检查规则）名称
    **取值范围**
    字符长度0-2048位
  data_list.[N].check_rule_id
    string    **参数解释**
    检查项ID
    **取值范围**
    字符长度0-64位
  data_list.[N].severity
    string    **参数解释**
    风险等级，包含如下:
    **取值范围**
    - Low    : 低危
    - Medium : 中危
    - High   : 高危
  data_list.[N].check_type
    string    **参数解释**
    配置检查（基线）的类型,Linux系统支持的基线一般check_type和check_name相同,例如SSH、CentOS 7。 Windows系统支持的基线一般check_type和check_name不相同，例如check_name为Windows的配置检查（基线），它的check_type包含Windows Server 2019 R2、Windows Server 2016 R2等。
    **取值范围**
    字符长度0-256位
  data_list.[N].check_type_name
    string    **参数解释**
    配置检查（基线）的类型名称, 一般为check_type + 系统基线检查|应用基线检查
    **取值范围**
    字符长度0-256位
  data_list.[N].standard
    string    **参数解释**
    标准类型，包含如下3种
    **取值范围**
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard : 通用安全标准
  data_list.[N].host_num
    integer    **参数解释**
    受影响的服务器的数量，进行了当前基线检测的服务器数量
    **取值范围**
    取值0-2147483647
  data_list.[N].failed_num
    integer    **参数解释**
    此检测项失败，且未忽略且未加白的主机数
    **取值范围**
    取值0-2147483647
  data_list.[N].scan_time
    integer    最新检测时间(ms)
  data_list.[N].statistics_scan_result
    string    **参数解释**
    检查项统计结果：
    **取值范围**
    - pass      : 已通过，表示此检查项涉及的主机，全部检查通过。
    - failed    : 未通过，表示此检查项涉及的主机，存在检查不通过，且不通过的主机中，存在未处理(忽略、加白)主机。
    - processed : 已处理，表示此检查项涉及的主机，存在未通过，但所有的未通过主机均已处理(忽略、加白)。
  data_list.[N].enable_fix
    integer    **参数解释**
    是否支持一键修复
    **取值范围**
    - 1 : 支持一键修复
    - 0 : 不支持
  data_list.[N].enable_click
    boolean    **参数解释**
    该检查项的 修复 & 验证 按钮是否可单击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
  data_list.[N].cancel_ignore_enable_click
    boolean    **参数解释**
    已忽略检查项是否可点击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
  data_list.[N].rule_params.[N].rule_param_id
    integer    **参数解释**
    检查项参数ID
    **取值范围**
    取值0-10
  data_list.[N].rule_params.[N].rule_desc
    string    **参数解释**
    检查项参数描述
    **取值范围**
    字符长度0-256位
  data_list.[N].rule_params.[N].default_value
    integer    **参数解释**
    检查项参数默认值
    **取值范围**
    取值0-2147483647
  data_list.[N].rule_params.[N].range_min
    integer    **参数解释**
    检查项参数可取最小值
    **取值范围**
    取值0-2147483647
  data_list.[N].rule_params.[N].range_max
    integer    **参数解释**
    检查项参数可取最大值
    **取值范围**
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cancel_ignore_enable_click": true,
      "check_rule_id": "2.1",
      "check_rule_name": "检查项名称",
      "check_type": "SSH",
      "check_type_name": "SSH 系统基线检查",
      "enable_click": true,
      "enable_fix": 1,
      "failed_num": 2,
      "host_num": 3,
      "scan_time": 9223372036854775807,
      "severity": "Low",
      "standard": "hw_standard",
      "tag": "网络配置"
    }
  ],
  "failed_num": 2,
  "pass_num": 7,
  "processed_num": 1,
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
