# UpdateSecurityRuleEnableStatus

修改识别规则状态接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/data-classification/rule/switch-status/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    string    path    识别规则id
  --enable
    optional    boolean    body    是否开启识别规则
```

## 请求示例

```bash
hcloud DataArtsStudio UpdateSecurityRuleEnableStatus --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    识别规则id
  rule_name
    string    识别规则名称
  enabled
    boolean    识别规则是否开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "rule_id": "8a9480a58b0d64a1018b137553670006",
  "rule_name": "Special_Administrative_Region"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
