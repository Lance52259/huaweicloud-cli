# UpdateAnticrawlerRule

更新JS脚本反爬虫防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/anticrawler/{{rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rule_id
    required    string    path    **参数解释：**
    JS反爬虫规则id，您可以通过查询JS脚本反爬虫规则列表（ListAnticrawlerRules）接口的响应体中的id字段获取规则id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --conditions.[N].category
    required    string    body    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - user-agent
    **默认取值：**
    不涉及
  --conditions.[N].logic_operation
    required    string    body    **参数解释：**
    条件列表匹配逻辑
    **约束限制：**
    不涉及
    **取值范围：**
    - contain_any: 包含任意一个
    - not_contain_all: 不包含全部
    - equal_any: 等于任意一个
    - not_equal_all: 不等于全部
    - prefix_any: 前缀匹配任意一个
    - not_prefix_all: 前缀不匹配全部
    - suffix_any: 后缀匹配任意一个
    - not_suffix_all: 后缀不匹配全部
    - contain: 包含
    - not_contain: 不包含
    - equal: 等于
    - not_equal: 不等于
    - prefix: 前缀匹配
    - not_prefix: 前缀不匹配
    - suffix: 后缀匹配
    - not_suffix: 后缀不匹配
    - len_equal: 长度等于
    - len_not_equal: 长度不等于
    - len_greater: 长度大于
    - len_less: 长度小于
    - len_greater_equal: 长度大于等于
    - len_less_equal: 长度小于等于
    - regular_match: 正则匹配
    - regular_not_match: 正则不匹配
    **默认取值：**
    不涉及
  --name
    required    string    body    **参数解释：**
    规则名称
    **约束限制：**
    长度范围：[1, 256]
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --priority
    required    integer    body    **参数解释：**
    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 65535]
    **默认取值：**
    不涉及
  --type
    required    string    body    **参数解释：**
    JS脚本反爬虫规则类型
    **约束限制：**
    不支持修改
    **取值范围：**
     - anticrawler_except_url: 防护所有路径模式，在该模式下，查询的JS脚本反爬虫规则为排除的防护路径规则
     - anticrawler_specific_url: 防护指定路径模式，在该模式下，查询的JS脚本反爬虫规则为指定要防护的路径规则
    **默认取值：**
    anticrawler_except_url
  --conditions.[N].contents.[N]
    optional    array<string>    body    **参数解释：**
    条件列表逻辑匹配内容
    **约束限制：**
    当logic_operation参数不以any或者all结尾时，需要传该参数；仅支持单个匹配内容
    **取值范围：**
    匹配内容字符串长度范围：[1, 4096]
    **默认取值：**
    不涉及
  --conditions.[N].value_list_id
    optional    string    body    **参数解释：**
    引用表ID
    **约束限制：**
    当logic_operation参数以any或者all结尾时，需要传该参数；引用表类型要与category类型保持一致
    **取值范围：**
    通过ListValueList接口获取引用表ID
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateAnticrawlerRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateAnticrawlerRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "conditions": [
      {
        "category": "url",
        "contents": [
          {}
        ],
        "logic_operation": "contain_any",
        "value_list_id": "string"
      }
    ],
    "name": "string",
    "priority": 0,
    "type": "anticrawler_except_url"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateAnticrawlerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  policyid
    string    策略id
  conditions.[N].category
    string    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - user-agent
    **默认取值：**
    不涉及
  conditions.[N].logic_operation
    string    **参数解释：**
    条件列表匹配逻辑
    **约束限制：**
    不涉及
    **取值范围：**
    - contain_any: 包含任意一个
    - not_contain_all: 不包含全部
    - equal_any: 等于任意一个
    - not_equal_all: 不等于全部
    - prefix_any: 前缀匹配任意一个
    - not_prefix_all: 前缀不匹配全部
    - suffix_any: 后缀匹配任意一个
    - not_suffix_all: 后缀不匹配全部
    - contain: 包含
    - not_contain: 不包含
    - equal: 等于
    - not_equal: 不等于
    - prefix: 前缀匹配
    - not_prefix: 前缀不匹配
    - suffix: 后缀匹配
    - not_suffix: 后缀不匹配
    - len_equal: 长度等于
    - len_not_equal: 长度不等于
    - len_greater: 长度大于
    - len_less: 长度小于
    - len_greater_equal: 长度大于等于
    - len_less_equal: 长度小于等于
    - regular_match: 正则匹配
    - regular_not_match: 正则不匹配
    **默认取值：**
    不涉及
  conditions.[N].contents.[N]
    array<string>    **参数解释：**
    条件列表逻辑匹配内容
    **约束限制：**
    当logic_operation参数不以any或者all结尾时，需要传该参数；仅支持单个匹配内容
    **取值范围：**
    匹配内容字符串长度范围：[1, 4096]
    **默认取值：**
    不涉及
  conditions.[N].value_list_id
    string    **参数解释：**
    引用表ID
    **约束限制：**
    当logic_operation参数以any或者all结尾时，需要传该参数；引用表类型要与category类型保持一致
    **取值范围：**
    通过ListValueList接口获取引用表ID
    **默认取值：**
    不涉及
  name
    string    规则名称
  type
    string    **参数解释：**
    JS脚本反爬虫规则类型
    **约束限制：**
    不涉及
    **取值范围：**
     - anticrawler_except_url: 防护所有路径模式，在该模式下，查询的JS脚本反爬虫规则为排除的防护路径规则
     - anticrawler_specific_url: 防护指定路径模式，在该模式下，查询的JS脚本反爬虫规则为指定要防护的路径规则
    **默认取值：**
    anticrawler_except_url
  timestamp
    integer    创建规则时间戳
  status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conditions": [
    {
      "category": "url",
      "contents": [
        "/test66"
      ],
      "logic_operation": "contain"
    }
  ],
  "id": "7e7983bf2c9c41029d642bcbf819346d",
  "name": "test66",
  "policyid": "0681f69f94ac408e9688373e45a61fdb",
  "priority": 50,
  "status": 1,
  "timestamp": 1678931492172,
  "type": "anticrawler_except_url"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
