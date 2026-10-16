# ListHostCheckRules

查询配置检查项影响到的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/host/check-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    required    string    query    **参数解释**
    配置检查（基线）的名称，如SSH、CentOS 7、Windows
    **约束限制**
    不涉及
    **取值范围**
    不涉及
    **默认取值**
    不涉及
  --host_id
    required    string    query    **参数解释**
    主机ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-64位
    **默认取值**
    不涉及
  --standard
    required    string    query    **参数解释**
    基线分类
    **约束限制**
    不涉及
    **取值范围**
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
    - cis_standard：通用安全标准
    
    **默认取值**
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
  --policy_group_id
    optional    string    query    **参数解释**
    策略组ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    **默认取值**
    不涉及
  --result_type
    optional    string    query    **参数解释**
    检测结果类型
    **约束限制**
    不涉及
    **取值范围**
    - safe：已通过
    - unhandled： 未处理
    - ignored：已忽略
    - fixing：修复中
    - fix-failed：修复失败
    - verifying：验证中
    - add_to_whitelist：已加白
    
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

1. 执行 `hcloud HSS ListHostCheckRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostCheckRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "result_type": "value",
    "severity": "value",
    "standard": "value",
    "tag": "value"
  }
}
```

```bash
hcloud HSS ListHostCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    单个基线检查项影响的主机总量
    **约束限制**
    不涉及
    **取值范围**
    不涉及
    **默认取值**
    不涉及
  data_list.[N].check_rule_id
    string    **参数解释**
    检查项id
    **取值范围**
    字符长度0-256位
  data_list.[N].check_rule_name
    string    **参数解释**
    检查项（检查规则）名称
    **取值范围**
    字符长度0-65534位
  data_list.[N].tag
    string    基线检查中检查项的检查类型
    - 访问控制
    - 服务配置
  data_list.[N].severity
    string    风险等级，包含如下:
      - Low : 低危
      - Medium : 中危
      - High : 高危
  data_list.[N].result_type
    string    **参数解释**
    检测结果类型
    **取值范围**
    - safe             : 已通过
    - unhandled        : 未处理
    - ignored          : 已忽略
    - fixing           : 修复中
    - fix-failed       : 修复失败
    - verifying        : 验证中
    - add_to_whitelist : 已加白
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
  data_list.[N].scan_time
    integer    **参数解释**
    检查项扫描时间(ms)
    **取值范围**
    不涉及
  data_list.[N].host_type
    string    **参数解释**
    主机类型，是cce则返回cce，否则返回null
    **取值范围**
    - cce
  data_list.[N].diff_description
    string    **参数解释**
    差异化展示提示信息
    **取值范围**
    字符长度0-2048位
  data_list.[N].description
    string    **参数解释**
    忽略或加白的描述
    **取值范围**
    字符长度0-512位
  data_list.[N].enable_fix
    integer    **参数解释**
    是否支持一键修复
    **取值范围**
    - 1 : 支持一键修复
    - 0 : 不支持
  data_list.[N].enable_click
    boolean    **参数解释**
    该检查项的修复 & 验证 按钮是否可单击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
  data_list.[N].enable_verify
    boolean    **参数解释**
    该检查项是否可验证，要求为Linux且agent版本>=3.2.24
    **取值范围**
    - true  : 可验证
    - false : 不可验证
  data_list.[N].cancel_ignore_enable_click
    boolean    **参数解释**
    已忽略检查项是否可点击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
  data_list.[N].fix_failed_reason
    string    **参数解释**
    修复失败原因
    **取值范围**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cancel_ignore_enable_click": true,
      "check_rule_id": "xxx",
      "check_rule_name": "xxx",
      "diff_description": "xxx",
      "enable_click": true,
      "enable_fix": 1,
      "enable_verify": true,
      "fix_failed_reason": "xxx",
      "host_type": "cce",
      "result_type": "unhandled",
      "rule_params": [
        {
          "default_value": 1,
          "range_max": 1,
          "range_min": 1,
          "rule_desc": "xxx",
          "rule_param_id": 1
        }
      ],
      "scan_time": 1,
      "severity": "Low",
      "tag": "访问控制"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
