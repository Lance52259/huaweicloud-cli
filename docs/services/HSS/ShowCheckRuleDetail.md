# ShowCheckRuleDetail

查询配置检查项检测报告。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/check-rule/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    required    string    query    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-255位
    **默认取值**:
    不涉及
  --check_rule_id
    required    string    query    **参数解释**:
     检查项ID，值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-config/{check_name}/check-rules
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-255位
    **默认取值**:
    不涉及
  --check_type
    required    string    query    **参数解释**:
     配置检查（基线）的类型,Linux系统支持的基线一般check_type和check_name相同,例如SSH、CentOS 7。 Windows系统支持的基线一般check_type和check_name不相同，例如check_name为Windows的配置检查（基线），它的check_type包含Windows Server 2019 R2、Windows Server 2016 R2等。check_type的值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-configs
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-255位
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
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowCheckRuleDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowCheckRuleDetail --skeleton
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
    "check_type": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ShowCheckRuleDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    **参数解释**:
    当前检查项（检测规则）的描述
    **取值范围**:
    不涉及
  reference
    string    **参数解释**:
    当前检查项（检测规则）的制定依据
    **取值范围**:
    不涉及
  audit
    string    **参数解释**:
    当前检查项（检测规则）的审计描述
    **取值范围**:
    不涉及
  remediation
    string    **参数解释**:
    当前检查项（检测规则）的修改建议
    **取值范围**:
    不涉及
  check_info_list.[N].check_description
    string    **参数解释**:
    检测用例描述
    **取值范围**:
    不涉及
  check_info_list.[N].current_value
    string    **参数解释**:
    当前结果
    **取值范围**:
    不涉及
  check_info_list.[N].suggest_value
    string    **参数解释**:
    期待结果
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit": "Run the following commands and verify that ClientAliveInterval is smaller than 300 and ClientAliveCountMax is 3 or less:\n#grep '^ClientAliveInterval' /etc/ssh/sshd_config\nClientAliveInterval 300(default is 0)\n#grep '^ClientAliveCountMax' /etc/ssh/sshd_config\nClientAliveCountMax 0(default is 3)",
  "check_info_list": [
    {
      "check_description": "description"
    },
    {
      "current_value": "current_value"
    },
    {
      "suggest_value": "suggest_value"
    }
  ],
  "description": "The two options ClientAliveInterval and ClientAliveCountMax control the timeout of SSH sessions. The ClientAliveInterval parameter sets a timeout interval in seconds after which if no data has been received from the client, sshd will send a message through the encrypted channel to request a response from the client. The ClientAliveCountMax parameter sets the number of client alive messages which may be sent without sshd receiving any messages back from the client. For example, if the ClientAliveInterval is set to 15s and the ClientAliveCountMax is set to 3, unresponsive SSH clients will be disconnected after approximately 45s.",
  "reference": "",
  "remediation": "Edit the /etc/ssh/sshd_config file to set the parameter as follows:\nClientAliveInterval 300\nClientAliveCountMax 0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
