# ShowWorkflowTemplate

获取工作流的详情及每条流转线的详情

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/workflow-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_category
    required    string    query    工作项类型
```

## 请求示例

```bash
hcloud ProjectMan ShowWorkflowTemplate --cli-profile=profileName --project_id=value --issue_category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.processNodes.[N].code
    string    状态编码
  result.processNodes.[N].name
    string    状态名称
  result.processFlows.[N].code
    string    流转线编码
  result.processFlows.[N].name
    string    流转线名称
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.code
    string    操作项
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.field_code
    string    字段名称
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.value_type
    string    默认值类型
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.field_range.{*}
    string    选择范围
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.field_operation
    string    判断条件
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.field_value.{*}
    string    默认值
  result.processFlows.[N].before_rule_validator.[N].configValue.[N].{*}.open
    boolean    操作项开关
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.code
    string    操作项
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.field_code
    string    字段名称
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.value_type
    string    默认值类型
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.field_range.{*}
    string    选择范围
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.field_operation
    string    判断条件
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.field_value.{*}
    string    默认值
  result.processFlows.[N].before_rule_configs.[N].configValue.[N].{*}.open
    boolean    操作项开关
  result.processFlows.[N].from_code
    string    流转线的入口状态
  result.processFlows.[N].to_code
    string    流转线的出口状态
  status
    string    状态码
  message
    string    响应信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"status\": \"success\",\n\t\"message\": null,\n\t\"result\": {\n\t\t\"process_nodes\": [\n\t\t\t{\n\t\t\t\t\"code\": \"Analyse\",\n\t\t\t\t\"name\": \"分析\"\n\t\t\t}\n\t\t],\n\t\t\"process_flows\": [\n\t\t\t{\n\t\t\t\t\"code\": \"Analyse2ToBeConfirmed\",\n\t\t\t\t\"name\": \"退回\",\n\t\t\t\t\"from_code\": \"Analyse\",\n\t\t\t\t\"to_code\": \"ToBeConfirmed\",\n\t\t\t\t\"before_rule_configs\": [],\n\t\t\t\t\"before_rule_validator\": []\n\t\t\t}\n\t\t]\n\t}\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
