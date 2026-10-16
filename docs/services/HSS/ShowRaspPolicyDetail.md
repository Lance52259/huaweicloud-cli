# ShowRaspPolicyDetail

查询防护策略详情：查询防护策略配置的相关检测规则信息，包含14种检测规则。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/policy/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    企业项目ID，查询所有企业项目时填写：all_granted_eps
  --policy_id
    required    string    query    策略ID
```

## 请求示例

```bash
hcloud HSS ShowRaspPolicyDetail --cli-profile=profileName --project_id=value --enterprise_project_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_name
    string    防护策略名称
  os_type
    string    **参数解释**
    操作系统类型
    **取值范围**
    包含以下两种:
    - Linux : linux系统
    - Windows: windows系统
  rule_list.[N].chk_feature_id
    integer    检测规则ID
  rule_list.[N].chk_feature_name
    string    检测规则标识
  rule_list.[N].chk_feature_desc
    string    检测规则描述
  rule_list.[N].feature_configure
    string    检测特性规则配置信息
  rule_list.[N].protective_action
    integer    **参数解释**:
    防护动作
    **约束限制**:
    不涉及
    **取值范围**:
    - 1：检测
    - 2: 检测并阻断/拦截    
    **默认取值**:
    不涉及
  rule_list.[N].optional_protective_action
    integer    **参数解释**:
    可选防护动作
    **约束限制**:
    不涉及
    **取值范围**:
    - 1：检测
    - 2: 检测并阻断/拦截
    - 3: 都可以      
    **默认取值**:
    不涉及
  rule_list.[N].enabled
    integer    开启状态，包含如下
    -0 开启
    -1 关闭
  rule_list.[N].editable
    integer    是否可编辑配置信息，包含如下
    -0 否  
    -1 是
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "os_type": "Linux",
  "policy_name": "zsctest",
  "rule_list": [
    {
      "chk_feature_desc": "检测防御SQL注入（SQL Injection）攻击，检测web应用是否存在对应漏洞",
      "chk_feature_id": 1,
      "chk_feature_name": "SQLI",
      "editable": 0,
      "enabled": 1,
      "feature_configure": "/hips/******-api/rasp/v1*****",
      "optional_protective_action": 1,
      "protective_action": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
