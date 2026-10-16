# ShowRiskConfigDetail

查询指定安全配置项的检查结果。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/risk-config/{{check_name}}/detail`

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
```

## 请求示例

1. 执行 `hcloud HSS ShowRiskConfigDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowRiskConfigDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "standard": "value"
  }
}
```

```bash
hcloud HSS ShowRiskConfigDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  severity
    string    **参数解释**:
    风险等级
    **取值范围**:
    - Low : 低危
    - Medium : 中危
    - High : 高危
  check_type
    string    **参数解释**:
    配置检查（基线）的类型,例如SSH、CentOS 7、Windows Server 2019 R2、Windows Server 2016 R2、MySQL5-Windows
    **取值范围**:
    不涉及
  check_type_desc
    string    **参数解释**:
    对配置检查（基线）类型的描述信息，概括当前基线包含的检查项是根据什么标准制定的，能够审计哪些方面的问题。
    **取值范围**:
    不涉及
  check_rule_num
    integer    **参数解释**:
    当前配置检查（基线）类型下，用户共检测了多少个检查项。例如标准类型为hw_standard的SSH基线，主机安全提供了17个检查项，但用户所有主机都只检测了SSH基线的其中5个检查项，check_rule_num就是5。用户有一台主机进行了全量检查项检测，check_rule_num就是17。
    **取值范围**:
    不涉及
  failed_rule_num
    integer    **参数解释**:
    未通过的检查项数量，check_rule_num中只要有一台主机没通过某个检查项，这个检查项就会被计算在failed_rule_num中
    **取值范围**:
    不涉及
  passed_rule_num
    integer    **参数解释**:
    已通过的检查项数量，check_rule_num中只要有一台主机通过了某个检查项，这个检查项就会被计算在passed_rule_num中
    **取值范围**:
    不涉及
  ignored_rule_num
    integer    **参数解释**:
    已忽略的检查项数量，check_rule_num中只要有一台主机忽略了某个检查项，这个检查项就会被计算在ignored_rule_num中
    **取值范围**:
    不涉及
  host_num
    integer    **参数解释**:
    受影响的服务器的数量，进行了当前基线检测的服务器数量
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_rule_num": 17,
  "check_type": "SSH",
  "check_type_desc": "This policy checks the basic security configuration items of the SSH service to improve the security of the SSH service.",
  "failed_rule_num": 15,
  "host_num": 2,
  "ignored_rule_num": 1,
  "passed_rule_num": 14,
  "severity": "Medium"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
