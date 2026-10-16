# DeleteAlarmRuleTemplate

该接口用于删除告警模板。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v4/{{project_id}}/alarm-rules-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    - 删除单个企业项目下实例，填写企业项目id。
    - 不填时，默认删除企业项目id为0下的实例。
  --alarm_rule_templates.[N]
    required    array<string>    body    告警模板id列表。
```

## 请求示例

1. 执行 `hcloud AOM DeleteAlarmRuleTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteAlarmRuleTemplate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_rule_templates": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteAlarmRuleTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].alarm_rule_template_name
    string    告警模板id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "200",
  "error_message": "success",
  "resources": [
    {
      "alarm_rule_template_name": "12427*****340773893"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02018002",
  "error_msg": "no template to be deleted is found!",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
