# ListRiskConfigCheckRules

查询指定安全配置项的检查项列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/risk-config/{{check_name}}/check-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    required    string    path    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --standard
    required    string    query    **参数解释**:
    标准类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    **默认取值**:
    不涉及
  --check_rule_name
    optional    string    query    **参数解释**:
    检查项（检查规则）名称，支持模糊匹配
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-2048位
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
  --host_id
    optional    string    query    **参数解释**:
    主机ID，不赋值时，查租户所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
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
  --result_type
    optional    string    query    **参数解释**:
    结果类型
    **约束限制**:
    不涉及
    **取值范围**:
    - safe : 已通过
    - unhandled : 未通过，且未忽略的
    - ignored : 未通过，且已忽略的
    **默认取值**:
    unhandled
  --severity
    optional    string    query    **参数解释**:
    风险等级
    **约束限制**:
    不涉及
    **取值范围**:
    - Security : 安全
    - Low : 低危
    - Medium : 中危
    - High : 高危
    - Critical : 危急
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListRiskConfigCheckRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRiskConfigCheckRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "result_type": "value",
    "severity": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ListRiskConfigCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    风险总数
    **取值范围**:
    不涉及
  data_list.[N].severity
    string    **参数解释**:
    风险等级
    **取值范围**:
    - Low：低危
    - Medium：中危
    - High：高危
  data_list.[N].check_name
    string    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **取值范围**:
    不涉及
  data_list.[N].check_type
    string    **参数解释**:
    配置检查（基线）的类型,Linux系统支持的基线一般check_type和check_name相同,例如SSH、CentOS 7。 Windows系统支持的基线一般check_type和check_name不相同，例如check_name为Windows的配置检查（基线），它的check_type包含Windows Server 2019 R2、Windows Server 2016 R2等。
    **取值范围**:
    不涉及
  data_list.[N].standard
    string    **参数解释**:
    标准类型
    **取值范围**:
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
  data_list.[N].check_rule_name
    string    **参数解释**:
    检查项（检查规则）名称
    **取值范围**:
    不涉及
  data_list.[N].check_rule_id
    string    **参数解释**:
    检查项ID
    **取值范围**:
    不涉及
  data_list.[N].host_num
    integer    **参数解释**:
    受影响的服务器的数量，进行了当前基线检测的服务器数量
    **取值范围**:
    不涉及
  data_list.[N].scan_result
    string    **参数解释**:
    检测结果
    **取值范围**:
    - pass : 检测通过
    - failed : 检测不通过
  data_list.[N].status
    string    **参数解释**:
    检测项状态
    **取值范围**:
    - safe : 无需处理
    - ignored : 已忽略
    - unhandled : 未处理
    - fixing : 修复中
    - fix-failed : 修复失败
    - verifying : 验证中
  data_list.[N].enable_fix
    integer    **参数解释**:
    是否支持一键修复
    **取值范围**:
    - 1：支持一键修复
    - 0：不支持
  data_list.[N].enable_click
    boolean    **参数解释**:
    该检查项的修复&忽略&验证按钮是否可单击
    **取值范围**:
    - true：按钮可单击
    - false：按钮不可单击
  data_list.[N].not_enable_click_description
    string    **参数解释**
    不可点击的原因
    **取值范围**
    字符长度0-512位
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
      "check_name": "SSH",
      "check_rule_id": "1.1",
      "check_rule_name": "Rule:Ensure that permissions on /etc/ssh/sshd_config are configured.",
      "check_type": "SSH",
      "enable_click": true,
      "enable_fix": 1,
      "host_num": 2,
      "rule_params": [
        {
          "default_value": 5,
          "range_max": 10,
          "range_min": 1,
          "rule_desc": "设置超时时间",
          "rule_param_id": 1
        },
        {
          "default_value": 10,
          "range_max": 20,
          "range_min": 1,
          "rule_desc": "设置重启次数",
          "rule_param_id": 2
        }
      ],
      "scan_result": "failed",
      "severity": "High",
      "standard": "hw_standard",
      "status": "unhandled"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
