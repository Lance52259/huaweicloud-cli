# ListL7rules

查询指定转发策略下关联的转发规则列表

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --l7policy_id
    required    string    path    转发策略id
  --admin_state_up
    optional    boolean    query    转发规则的管理状态；取值范围： true/false。该字段为预留字段，暂未启用。默认为true。
  --compare_type
    optional    string    query    转发匹配方式：
    type为HOST_NAME时，取值范围：EQUAL_TO：精确匹配；
    type为PATH时，取值范围：REGEX：正则匹配；STARTS_WITH：前缀匹配；EQUAL_TO：精确匹配。
  --id
    optional    string    query    转发规则ID。
  --invert
    optional    boolean    query    是否反向匹配；取值范围：true/false。默认值：false；该字段为预留字段，暂未启用。
  --key
    optional    string    query    匹配内容的键值。默认为null。该字段为预留字段，暂未启用。
  --limit
    optional    integer    query    分页查询中每页的转发规则个数
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的转发规则的id。不指定时表示查询第一页。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --provisioning_status
    optional    string    query    转发规则的配置状态，可以为ACTIVE、PENDING_CREATE 或者ERROR。默认值：ACTIVE；该字段为预留字段，暂未启用。
  --type
    optional    string    query    转发规则的匹配类型。取值范围：HOST_NAME：匹配请求中的域名；PATH：匹配请求中的路径；同一个转发策略下转发规则的type不能重复。
  --value
    optional    string    query    匹配内容的值。
    当type为HOST_NAME时，取值范围：String (100)，字符串只能包含英文字母、数字、“-”或“.”，且必须以字母或数字开头。
    当type为PATH时，取值范围：String (128)。当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:| \/()[]{}，且必须以"/"开头。
```

## 请求示例

1. 执行 `hcloud ELB ListL7rules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListL7rules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "compare_type": "value",
    "id": "value",
    "invert": true,
    "key": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "provisioning_status": "value",
    "type": "value",
    "value": "value"
  }
}
```

```bash
hcloud ELB ListL7rules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    转发规则ID
  rules.[N].provisioning_status
    string    转发规则的配置状态；该字段为预留字段，暂未启用。默认为ACTIVE。
  rules.[N].tenant_id
    string    转发规则所在的项目ID。
  rules.[N].project_id
    string    转发规则所在的项目ID。
  rules.[N].admin_state_up
    boolean    转发规则的管理状态；该字段为预留字段，暂未启用。默认为true。
  rules.[N].type
    string    转发规则的匹配内容
  rules.[N].compare_type
    string    转发规则的匹配方式。type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX， STARTS_WITH，EQUAL_TO。
  rules.[N].invert
    boolean    是否反向匹配。使用说明：固定为false。该字段能更新但不会生效。
  rules.[N].key
    string    匹配内容的键值。目前匹配内容为HOST_NAME和PATH时，该字段不生效。该字段能更新但不会生效。
  rules.[N].value
    string    匹配内容的值。其值不能包含空格。使用说明：当type为HOST_NAME时，取值范围：String(100)，字符串只能包含英文字母、数字、“-”或“.”，且必须以字母或数字开头。当type为PATH时，取值范围：String(128)。当转发规则的compare_type为STARTS_WITH，EQUAL_TO时，字符串只能包含英文字母、数字、^-%#&$.*+?,=!:| \/()[]{}，且必须以"/"开头。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "admin_state_up": true,
      "compare_type": "EQUAL_TO",
      "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3",
      "invert": false,
      "key": null,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "type": "HOST_NAME",
      "value": "www.test.com"
    },
    {
      "admin_state_up": true,
      "compare_type": "EQUAL_TO",
      "id": "f02b3bca-69d2-4335-a3fa-a8054e996213",
      "invert": false,
      "key": null,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "type": "PATH",
      "value": "/aaa.html"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
