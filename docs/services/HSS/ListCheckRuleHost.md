# ListCheckRuleHost

查询配置检查项影响到的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/check-rule/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_rule_id
    required    string    query    **参数解释**
    具体基线检查项id
    **约束限制**
    不涉及
    **取值范围**
    - 值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-config/{check_name}/check-rules
    
    **默认取值**
    不涉及
  --standard
    required    string    query    **参数解释**
    基线分类
    **约束限制**
    不涉及
    **取值范围**
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard：通用安全标准
    
    **默认取值**
    不涉及
  --check_cce
    optional    boolean    query    **参数解释**:
    是否只筛选cce主机，已废弃
    **约束限制**:
    不涉及
    **取值范围**:
    -true：是。
    -false：否。
    
    **默认取值**:
    false
  --check_name
    optional    string    query    **参数解释**
    配置检查（基线）的名称，如SSH、CentOS 7、Windows，与check_type相比，会多-PID之类的进程信息，通过具体基线维度查询时，传check_name
    **约束限制**
    不涉及
    **取值范围**
    不涉及
    **默认取值**
    不涉及
  --check_type
    optional    string    query    **参数解释**
    配置检查（基线）的类型，如SSH、CentOS 7、Windows，通过检查项维度查询时，传check_type
    **约束限制**
    不涉及
    **取值范围**
    不涉及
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
  --host_name
    optional    string    query    **参数解释**
    主机名称或ip
    **约束限制**
    不涉及
    **取值范围**
    不涉及
    **默认取值**
    不涉及
  --host_type
    optional    string    query    **参数解释**
    主机类型，已废弃
    **约束限制**
    不涉及
    **取值范围**
    - cce
    
    **默认取值**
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
  --policy_group_id
    optional    string    query    **参数解释**
    策略组ID，已废弃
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
    - safe             : 已通过
    - unhandled        : 未处理
    - ignored          : 已忽略
    - fixing           : 修复中
    - fix-failed       : 修复失败
    - verifying        : 验证中
    - add_to_whitelist : 已加白
    
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListCheckRuleHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCheckRuleHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_cce": true,
    "check_name": "value",
    "check_rule_id": "value",
    "check_type": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "host_type": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "result_type": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ListCheckRuleHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    单个基线检查项影响的主机总量
    **取值范围**
    取值0-2147483647
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].check_name
    string    **参数解释**
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **取值范围**
    字符长度0-256位
  data_list.[N].baseline_name
    string    **参数解释**
    基线的名称，例如SSH 应用基线检查、CentOS 7 系统基线检查、Windows 系统基线检查
    **取值范围**
    字符长度0-256位
  data_list.[N].host_public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_private_ip
    string    **参数解释**
    服务器私有IP
    **取值范围**
    字符长度0-256位
  data_list.[N].scan_time
    integer    **参数解释**
    扫描时间(ms)
    **取值范围**
    取值0-9223372036854775807
  data_list.[N].failed_num
    integer    **参数解释**
    风险项数量
    **取值范围**
    取值0-2147483647
  data_list.[N].passed_num
    integer    **参数解释**
    通过项数量
    **取值范围**
    取值0-2147483647
  data_list.[N].diff_description
    string    **参数解释**
    差异化展示提示信息
    **取值范围**
    字符长度0-512位
  data_list.[N].description
    string    **参数解释**
    忽略或加白的备注
    **取值范围**
    字符长度0-1024位
  data_list.[N].host_type
    string    **参数解释**
    主机类型，当主机为cce类型时，返回cce
    **取值范围**
    - cce
  data_list.[N].enable_fix
    integer    **参数解释**
    是否支持一键修复
    **取值范围**
    - 1 : 支持一键修复
    - 0 : 不支持
  data_list.[N].enable_verify
    boolean    **参数解释**
    该检查项是否可验证，要求为Linux且agent版本>=3.2.24
    **取值范围**
    - true  : 可验证
    - false : 不可验证
  data_list.[N].enable_click
    boolean    **参数解释**
    该检查项的修复&忽略&验证按钮是否可单击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
  data_list.[N].cancel_ignore_enable_click
    boolean    **参数解释**
    已忽略检查项是否可点击
    **取值范围**
    - true  : 按钮可单击
    - false : 按钮不可单击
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
    - add_to_whitelist : 已加白(表示检测失败，但已进行加白)
  data_list.[N].fix_failed_reason
    string    **参数解释**
    修复失败原因
    **取值范围**
    字符长度0-256位
  data_list.[N].cluster_id
    string    **参数解释**
    集群ID
    **取值范围**
    字符长度0-64位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "check_name": "SSH",
      "host_id": "852d2054-ae2e-11f0-a086-fa163e358d0a",
      "host_name": "name",
      "host_private_ip": "192.168.0.108",
      "result_type": "unhandled",
      "scan_time": 1760988017640
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
