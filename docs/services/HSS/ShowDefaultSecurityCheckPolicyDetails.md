# ShowDefaultSecurityCheckPolicyDetails

查询基线的详细检查项。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/security-checks/default-policy/details`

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
  --standard
    required    string    query    **参数解释**
    标准类型
    **约束限制**
    不涉及
    **取值范围**
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard: 通用安全标准
    
    **默认取值**
    不涉及
  --support_os
    required    string    query    **参数解释**
    策略支持的操作系统类型
    **约束限制**
    不涉及
    **取值范围**
    - Linux : Linux操作系统
    - Windows : Windows操作系统
    
    **默认取值**
    Linux
  --check_rule_name
    optional    string    query    **参数解释**
    配置检查（基线）检查项的名称
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-2048位
    **默认取值**
    不涉及
  --check_type
    optional    string    query    **参数解释**
    配置检查（基线）的类型,例如SSH、CentOS 7、Windows Server 2019 R2、Windows Server 2016 R2、MySQL5-Windows、weakpwd、pwdcomplexity
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-256位
    **默认取值**
    不涉及
  --checked
    optional    boolean    query    **参数解释**
    默认是否被选中
    **约束限制**
    不涉及
    **取值范围**
    false : 不选中
    true  : 默认
    
    **默认取值**
    true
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
  --group_id
    optional    string    query    **参数解释**
    策略组ID
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    **默认取值**
    不涉及
  --level
    optional    string    query    **参数解释**
    配置检查（基线）检查项的版本信息
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-32位
    **默认取值**
    不涉及
  --severity
    optional    string    query    **参数解释**
    配置检查（基线）检查项的风险程度
    **约束限制**
    不涉及
    **取值范围**
    - Low    : 低危
    - Medium : 中危
    - High   : 高危
    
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

1. 执行 `hcloud HSS ShowDefaultSecurityCheckPolicyDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowDefaultSecurityCheckPolicyDetails --skeleton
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
    "checked": true,
    "enterprise_project_id": "value",
    "group_id": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "standard": "value",
    "support_os": "value",
    "tag": "value"
  }
}
```

```bash
hcloud HSS ShowDefaultSecurityCheckPolicyDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    检查项列表总数
    **取值范围**
    取值0-2147483647
  check_details.[N].key
    string    **参数解释**
    检查项唯一值
    **取值范围**
    字符长度0-256位
  check_details.[N].check_rule_id
    string    **参数解释**
    检查项id
    **取值范围**
    字符长度0-256位
  check_details.[N].check_rule_name
    string    **参数解释**
    检查项（检查规则）名称
    **取值范围**
    字符长度0-65534位
  check_details.[N].check_rule_type
    integer    **参数解释**
    检查项类型是否是数值类型
    **取值范围**
    - 1 : 是
    - 0 : 不是
  check_details.[N].check_type
    string    **参数解释**
    配置检查（基线）的类型，例如SSH、CentOS 7、Windows
    **取值范围**
    字符长度0-256位
  check_details.[N].severity
    string    **参数解释**
    检查项的风险程度
    **取值范围**
    - Low    : 低危
    - Medium : 中危
    - High   : 高危
  check_details.[N].level
    string    **参数解释**
    配置检查（基线）检查项的版本信息
    **取值范围**
    字符长度0-32位
  check_details.[N].checked
    boolean    **参数解释**
    检查项是否被选中
    **取值范围**
    - true  : 被选中
    - false : 未被选中
  check_details.[N].rule_params.[N].rule_param_id
    integer    **参数解释**
    检查项参数ID
    **取值范围**
    取值0-10
  check_details.[N].rule_params.[N].rule_desc
    string    **参数解释**
    检查项参数描述
    **取值范围**
    字符长度0-256位
  check_details.[N].rule_params.[N].default_value
    integer    **参数解释**
    检查项参数默认值
    **取值范围**
    取值0-2147483647
  check_details.[N].rule_params.[N].range_min
    integer    **参数解释**
    检查项参数可取最小值
    **取值范围**
    取值0-2147483647
  check_details.[N].rule_params.[N].range_max
    integer    **参数解释**
    检查项参数可取最大值
    **取值范围**
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_details": [
    {
      "check_rule_id": "1.1",
      "check_rule_name": "禁止启用FTP服务（自动）",
      "check_rule_type": 1,
      "check_type": "SSH",
      "checked": true,
      "key": "hw_standard-SSH-访问控制",
      "level": "level1/level2",
      "rule_params": [
        {
          "default_value": 2147483647,
          "range_max": 2147483647,
          "range_min": 2147483647,
          "rule_desc": "数字大小",
          "rule_param_id": 10
        }
      ],
      "severity": "High"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
