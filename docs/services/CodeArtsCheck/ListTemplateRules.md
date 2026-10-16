# ListTemplateRules

根据项目ID、规则集ID等条件查询规则列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/ruleset/{{ruleset_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ruleset_id
    required    string    path    规则集ID
  --types
    required    string    query    规则状态
    
    '1查询全部，2已启动，3未启用'
  --languages
    optional    string    query    规则语言
  --limit
    optional    integer    query    每页显示的数量
  --offset
    optional    integer    query    分页索引，偏移量
  --tags
    optional    string    query    规则所属标签
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck ListTemplateRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ListTemplateRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "ruleset_id": "value"
  },
  "query": {
    "languages": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "types": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ListTemplateRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info.[N].rule_id
    string    规则id
  info.[N].rule_language
    string    规则所属语言
  info.[N].rule_name
    string    规则名称
  info.[N].rule_severity
    string    规则问题级别
  info.[N].rule_tages
    string    规则标签
  info.[N].checked
    string    规则状态0：未启用，1：已启用
  info.[N].rule_config_list.[N].id
    integer    规则配置ID
  info.[N].rule_config_list.[N].rule_id
    integer    规则ID
  info.[N].rule_config_list.[N].default_value
    string    默认值
  info.[N].rule_config_list.[N].option_value
    string    当前
  info.[N].rule_config_list.[N].option_key
    string    当前规则配置项key
  info.[N].rule_config_list.[N].option_name
    string    当前规则配置项名称
  info.[N].rule_config_list.[N].template_id
    string    规则集id
  info.[N].rule_config_list.[N].description
    string    描述
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info": [
    {
      "checked": "1",
      "rule_config_list": [],
      "rule_id": "1614",
      "rule_language": "cpp",
      "rule_name": "A buffer must have size of 2 integers if used as parameter of pipe().",
      "rule_severity": "1",
      "rule_tages": "cwe"
    },
    {
      "checked": "1",
      "rule_config_list": [
        {
          "default_value": "20",
          "description": "代码复杂度超过阈值，则会被识别为超大圈复杂度，与圈复杂度统计区别在于统计SWITCH的时候，只统计SWITCH的个数，不统计case,default，必填",
          "id": 250,
          "option_key": "threshold",
          "option_name": "新增阈值",
          "option_value": "10",
          "rule_id": 11707,
          "template_id": "906e7eac47dd4bde9c984f5e6f2a54e8"
        },
        {
          "default_value": "20",
          "description": "代码复杂度超过阈值，则会被识别为超大圈复杂度。与圈复杂度统计区别在于统计SWITCH的时候，只统计SWITCH的个数，不统计case,default，修改阈值要比新增阈值大，非必填",
          "id": 251,
          "option_key": "threshold_modify",
          "option_name": "修改阈值",
          "option_value": "30",
          "rule_id": 11707,
          "template_id": "906e7eac47dd4bde9c984f5e6f2a54e8"
        }
      ],
      "rule_id": "1611",
      "rule_language": "cpp",
      "rule_name": "A buffer must have size of 2 integers if used as parameter of pipe().",
      "rule_severity": "1",
      "rule_tages": "cwe"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
