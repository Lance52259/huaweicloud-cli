# ShowCheckRuleFixFailDetail

查询检查项修复失败原因。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/check-rule/fail-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_rule_id
    required    string    query    **参数解释**:
     检查项ID，值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-config/{check_name}/check-rules
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-255位
    **默认取值**:
    不涉及
  --check_name
    optional    string    query    **参数解释** :
    "配置检查（基线）的名称，例如SSH、CentOS 7、Windows"。
    **约束限制** :
    不涉及
    **取值范围** :
    字符长度1-256位
    **默认取值** :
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
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --standard
    optional    string    query    **参数解释**:
    标准类型。
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard : 等保合规标准
    - hw_standard : 云安全实践标准
    - cis_standard : 通用安全标准
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowCheckRuleFixFailDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowCheckRuleFixFailDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_id": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ShowCheckRuleFixFailDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fail_detail_list.[N].fix_fail_reason
    string    **参数解释**:
    修复失败原因
    **取值范围**:
    字符长度0-65534位
  fail_detail_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fail_detail_list": [
    {
      "fix_fail_reason": "fix error",
      "host_name": "host name"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
