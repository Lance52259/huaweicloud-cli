# CreateRuleset

可根据需求灵活的组合规则。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/ruleset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_default
    required    string    body    如果有基于的规则集则是1，没有基于的规则集则是0
  --language
    required    string    body    规则集语言
  --project_id
    required    string    body    项目ID
  --rule_ids
    required    string    body    新启用规则ids
  --template_name
    required    string    body    新规则集名称
  --custom_attributes.[N].attribute
    optional    string    body    配置项属性，severity：为问题级别
  --custom_attributes.[N].rules.[N].rule_config_list.[N].default_value
    optional    string    body    默认值
  --custom_attributes.[N].rules.[N].rule_config_list.[N].description
    optional    string    body    描述
  --custom_attributes.[N].rules.[N].rule_config_list.[N].id
    optional    integer    body    规则配置ID
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_key
    optional    string    body    当前规则配置项key
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_name
    optional    string    body    当前规则配置项名称
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_value
    optional    string    body    当前
  --custom_attributes.[N].rules.[N].rule_config_list.[N].rule_id
    optional    integer    body    规则ID
  --custom_attributes.[N].rules.[N].rule_config_list.[N].template_id
    optional    string    body    规则集id
  --custom_attributes.[N].rules.[N].rule_id
    optional    string    body    规则ID
  --custom_attributes.[N].rules.[N].value
    optional    string    body    attribute的问题级别，0致命，1严重，2一般，3提示
  --template_id
    optional    string    body    规则集ID
  --uncheck_ids
    optional    string    body    新关闭规则id
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck CreateRuleset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CreateRuleset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_attributes": [
      {
        "attribute": "value",
        "rules": [
          {
            "rule_config_list": [
              {
                "default_value": "value",
                "description": "value",
                "id": 1,
                "option_key": "value",
                "option_name": "value",
                "option_value": "value",
                "rule_id": 1,
                "template_id": "value"
              }
            ],
            "rule_id": "value",
            "value": "value"
          }
        ]
      }
    ],
    "is_default": "value",
    "language": "value",
    "project_id": "value",
    "rule_ids": "value",
    "template_id": "value",
    "template_name": "value",
    "uncheck_ids": "value"
  }
}
```

```bash
hcloud CodeArtsCheck CreateRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_id
    string    规则集ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "template_id": "c53417a4804f45eba9c11991131c9e79"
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
