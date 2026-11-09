# CreateRuleset

可根据需求灵活的组合规则。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/ruleset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --is_default
    required    string    body    **参数解释:**
    是否基于已存在的规则集创建新规则集。
    **约束限制:**
    只能填0或1。
    **取值范围:**
    - 0：新建空白规则集。
    - 1：基于已存在的规则集创建新规则集。
    **默认取值:**
    不涉及。
  --language
    required    string    body    **参数解释:**
    规则集语言。
    **约束限制:**
    只能选择当前系统上支持的语言。
    **取值范围:**
    只能传一种语言。当前支持的语言有：
    - ARKTS
    - C#
    - CANGJIE
    - C++
    - CSS
    - GO
    - HTML
    - JAVA
    - JAVASCRIPT
    - KOTLIN
    - LUA
    - PHP
    - PYTHON
    - RUST
    - SCALA
    - SHELL
    - SQL
    - TERRAFORM
    - TYPESCRIPT
    - AZURERESOURCEMANAGER
    - DOCKER
    - KUBERNETES
    **默认取值:**
    不涉及。
  --project_id
    required    string    body    **参数解释:**
    项目的32位UUID，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk)[查询项目列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口获取。
    **约束限制:**
    不涉及。
    **取值范围:**
    长度为[1~32]个字符。
    **默认取值:**
    不涉及。
  --template_name
    required    string    body    **参数解释:**
    新规则集名称。
    **约束限制:**
    不能含有任意中英文，数字，点，连字符-及下划线_以外的特殊字符。
    **取值范围:**
    任意中英文，数字，点，连字符-及下划线_。长度为[1~128]个字符。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].attribute
    optional    string    body    **参数解释:**
    配置项属性，severity：为规则告警等级。
    **约束限制:**
    不涉及。
    **取值范围:**
    severity。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].default_value
    optional    string    body    **参数解释:**
    配置参数默认阈值。
    **约束限制:**
    不涉及。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].description
    optional    string    body    **参数解释:**
    配置参数的描述。可不填。
    **约束限制:**
    不涉及。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].id
    optional    integer    body    **参数解释:**
    规则配置ID。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则配置ID。
    **约束限制:**
    不涉及。
    **取值范围:**
    32位UUID。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_key
    optional    string    body    **参数解释:**
    当前规则配置项key。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则配置ID。
    **约束限制:**
    需要和规则ID相匹配。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_name
    optional    string    body    **参数解释:**
    当前规则配置项key。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则配置ID。
    **约束限制:**
    需要和规则ID相匹配。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_value
    optional    string    body    **参数解释:**
    配置参数新阈值。
    **约束限制:**
    不涉及。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].rule_id
    optional    string    body    **参数解释:**
    工具规则ID，即可配置阈值规则的各种阈值对应的ID，当前无便利手段获取，请联系客服咨询。
    **约束限制:**
    不涉及。
    **取值范围:**
    32位UUID。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_config_list.[N].template_id
    optional    string    body    **参数解释:**
    规则集ID。可调用[[查询规则集列表](https://support.huaweicloud.com/api-codecheck/ListRulesets.html)](tag:hws)[[查询规则集列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRulesets.html)](tag:hws_hk)[查询规则集列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则集ID。
    **约束限制:**
    不涉及。
    **取值范围:**
    32位UUID。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].rule_id
    optional    string    body    **参数解释:**
    规则ID。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取。
    **约束限制:**
    不涉及。
    **取值范围:**
    32位项目ID。
    **默认取值:**
    不涉及。
  --custom_attributes.[N].rules.[N].value
    optional    string    body    **参数解释:**
    attribute的告警等级。
    **约束限制:**
    不涉及。
    **取值范围:**
    - 0：致命。
    - 1：严重。
    - 2：一般。
    - 3：提示。
    **默认取值:**
    不涉及。
  --rule_ids
    optional    string    body    **参数解释:**
    新启用规则ID集合，启用多条规则时，id用英文逗号相连。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则ID。
    **约束限制:**
    规则ID为32位UUID，多个ID之间用英文逗号分隔。例如："00034fc32ee045388365d42ca4e07fe1,002c2eda6d6c11edab16fa163e0fa374"。
    **取值范围:**
    长度为[1~4000]个字符。
    **默认取值:**
    不涉及。
  --template_id
    optional    string    body    **参数解释:**
    规则集ID。当is_default参数为1时，该参数需要传参。可调用[[查询规则集列表](https://support.huaweicloud.com/api-codecheck/ListRulesets.html)](tag:hws)[[查询规则集列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRulesets.html)](tag:hws_hk)[查询规则集列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取已存在的规则集ID。
    **约束限制:**
    32位UUID。例如："da303d80d2594faca60dbcc2e29c18aa"。
    **取值范围:**
    不涉及。
    **默认取值:**
    不涉及。
  --uncheck_ids
    optional    string    body    **参数解释:**
    新关闭规则ID集合，多个ID用英文逗号相连。可调用[[获取规则列表接口](https://support.huaweicloud.com/api-codecheck/ListRules.html)](tag:hws)[[获取规则列表接口](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ListRules.html)](tag:hws_hk)[获取规则列表接口](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)获取规则ID。
    **约束限制:**
    规则ID为32位UUID，多个ID之间用英文逗号分隔。例如："00034fc32ee045388365d42ca4e07fe1,002c2eda6d6c11edab16fa163e0fa374"。
    **取值范围:**
    长度为[1~4000]个字符。
    **默认取值:**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck CreateRuleset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CreateRuleset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_attributes": [
      {
        "attribute": "severity",
        "rules": [
          {
            "rule_config_list": [
              {
                "default_value": 20,
                "description": "代码复杂度超过阈值，则会被识别为超大圈复杂度，与圈复杂度统计区别在于统计SWITCH的时候，只统计SWITCH的个数，不统计case,default，必填",
                "id": 251,
                "option_key": "threshold",
                "option_name": "threshold",
                "option_value": 10,
                "rule_id": 11707,
                "template_id": "99f573075fe24e769ad96c676511c823"
              }
            ],
            "rule_id": "00034fc32ee045388365d42ca4e07fe1",
            "value": 2
          }
        ]
      }
    ],
    "is_default": "0",
    "language": "java",
    "project_id": "24b97ef1e7a042fb912625b14c8e99f0",
    "rule_ids": "00034fc32ee045388365d42ca4e07fe1,002c2eda6d6c11edab16fa163e0fa374",
    "template_id": "da303d80d2594faca60dbcc2e29c18aa",
    "template_name": "自定义test",
    "uncheck_ids": "00321aaf6d6711edab16fa163e0fa374,004c30006d6511edab16fa163e0fa374"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck CreateRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
