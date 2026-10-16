# ChangeCheckRuleAction

对未通过的配置检查项进行忽略/取消忽略/修复/验证操作。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/baseline/check-rule/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    query    **参数解释**:
    对检查项的操作类型
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - unignore：取消忽略
    - fix：修复
    - verify：验证
    - add_to_whitelist：加白
    
    **默认取值**:
    ignore
  --check_cce
    optional    boolean    query    **参数解释**:
    是否校验cce
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    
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
    字符长度1-128位。
    **默认取值**:
    不涉及
  --check_rules.[N].check_name
    optional    string    body    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --check_rules.[N].check_rule_id
    optional    string    body    **参数解释**:
    检查项ID，值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-config/{check_name}/check-rules
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --check_rules.[N].fix_values.[N].fix_value
    optional    integer    body    **参数解释**:
    修复检查项参数具体值
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小范围0-512
    **默认取值**:
    不涉及
  --check_rules.[N].fix_values.[N].rule_param_id
    optional    integer    body    **参数解释**:
    检查项的参数ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符串大小范围1-128
    **默认取值**:
    不涉及
  --check_rules.[N].standard
    optional    string    body    **参数解释**:
    基线标准
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard：等保合规
    - hw_standard：云安全实践
    - cis_standard：通用安全标准
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ChangeCheckRuleAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeCheckRuleAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "check_rules": [
      {
        "check_name": "value",
        "check_rule_id": "value",
        "fix_values": [
          {
            "fix_value": 1,
            "rule_param_id": 1
          }
        ],
        "standard": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "check_cce": true,
    "enterprise_project_id": "value",
    "host_id": "value"
  }
}
```

```bash
hcloud HSS ChangeCheckRuleAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
