# UpdateL7rule

更新指定的转发规则

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules/{{l7rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy_id
    required    string    path    待更新的转发规则所在的转发策略id
  --l7rule_id
    required    string    path    待更新的转发规则id
  --rule.admin_state_up
    optional    boolean    body    转发规则的管理状态；取值范围： true/false。该字段为预留字段，暂未启用。默认为true。
  --rule.compare_type
    optional    string    body    转发匹配方式：
    type为HOST_NAME时，取值范围：EQUAL_TO：精确匹配；t
    ype为PATH时，取值范围：REGEX：正则匹配；STARTS_WITH：前缀匹配；EQUAL_TO：精确匹配。
  --rule.invert
    optional    boolean    body    是否反向匹配；取值范围：true/false。默认值：false；该字段为预留字段，暂未启用。
  --rule.key
    optional    string    body    匹配内容的键值。默认为null。该字段为预留字段，暂未启用。
  --rule.value
    optional    string    body    匹配内容的值。不能包含空格。
    当type为HOST_NAME时，取值范围：String (100)，字符串只能包含英文字母、数字、“-”或“.”，且必须以字母或数字开头。
    当type为PATH时，取值范围：String (128)。当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:| \/()[]{}，且必须以"/"开头。
```

## 请求示例

1. 执行 `hcloud ELB UpdateL7rule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateL7rule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule": {
      "admin_state_up": true,
      "compare_type": "value",
      "invert": true,
      "key": "value",
      "value": "value"
    }
  },
  "path": {
    "l7policy_id": "value",
    "l7rule_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateL7rule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule.id
    string    转发规则ID
  rule.provisioning_status
    string    转发规则的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  rule.tenant_id
    string    转发规则所在的项目ID。
  rule.project_id
    string    转发规则所在的项目ID。
  rule.admin_state_up
    boolean    转发规则的管理状态；该字段为预留字段，暂未启用。默认为true。
  rule.type
    string    转发规则的匹配内容
  rule.compare_type
    string    转发规则的匹配方式。type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX， STARTS_WITH，EQUAL_TO。
  rule.invert
    boolean    是否反向匹配。使用说明：固定为false。该字段能更新但不会生效。
  rule.key
    string    匹配内容的键值。目前匹配内容为HOST_NAME和PATH时，该字段不生效。该字段能更新但不会生效。
  rule.value
    string    匹配内容的值。其值不能包含空格。使用说明：当type为HOST_NAME时，取值范围：String(100)，字符串只能包含英文字母、数字、“-”或“.”，且必须以字母或数字开头。当type为PATH时，取值范围：String(128)。当转发规则的compare_type为STARTS_WITH，EQUAL_TO时，字符串只能包含英文字母、数字、^-%#&$.*+?,=!:| \/()[]{}，且必须以"/"开头。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule": {
    "admin_state_up": true,
    "compare_type": "STARTS_WITH",
    "id": "01fe7a22-b15b-49c7-85a5-a71b75b89880",
    "invert": false,
    "key": null,
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "provisioning_status": "ACTIVE",
    "tenant_id": "060576782980d5762f9ec014dd2f1148",
    "type": "PATH",
    "value": "/"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
