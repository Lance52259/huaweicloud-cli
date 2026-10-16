# ListAnticrawlerRules

查询JS脚本反爬虫规则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{policy_id}}/anticrawler`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --limit
    optional    integer    query    **参数解释：**
    查询返回记录的数量限制，与参数offset一起使用，如果offset未设置值，则limit无效
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 65535]
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    偏移量，表示查询该偏移量之后的记录，与参数limit一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 65535]
    **默认取值：**
    不涉及
  --page
    optional    integer    query    **参数解释：**
    当前页码，与参数pagesize一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 记录数/pagesize]
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    每页大小，与参数page一起使用
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 2147483647]
    **默认取值：**
    1000
  --type
    optional    string    query    **参数解释：**
    JS脚本反爬虫规则防护模式
    **约束限制：**
    不涉及
    **取值范围：**
     - anticrawler_except_url: 防护所有路径模式，在该模式下，查询的JS脚本反爬虫规则为排除的防护路径规则
     - anticrawler_specific_url: 防护指定路径模式，在该模式下，查询的JS脚本反爬虫规则为指定要防护的路径规则
    **默认取值：**
    anticrawler_except_url
```

## 请求示例

1. 执行 `hcloud WAF ListAnticrawlerRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAnticrawlerRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "page": 1,
    "pagesize": 1,
    "type": "value"
  }
}
```

```bash
hcloud WAF ListAnticrawlerRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    该策略下反爬虫规则数量
  items.[N].id
    string    规则id
  items.[N].policyid
    string    策略id
  items.[N].conditions.[N].category
    string    **参数解释：**
    字段类型
    **约束限制：**
    不涉及
    **取值范围：**
     - url
     - user-agent
    **默认取值：**
    不涉及
  items.[N].conditions.[N].logic_operation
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
  items.[N].conditions.[N].contents.[N]
    array<string>    **参数解释：**
    条件列表逻辑匹配内容
    **约束限制：**
    当logic_operation参数不以any或者all结尾时，需要传该参数；仅支持单个匹配内容
    **取值范围：**
    匹配内容字符串长度范围：[1, 4096]
    **默认取值：**
    不涉及
  items.[N].conditions.[N].value_list_id
    string    **参数解释：**
    引用表ID
    **约束限制：**
    当logic_operation参数以any或者all结尾时，需要传该参数；引用表类型要与category类型保持一致
    **取值范围：**
    通过ListValueList接口获取引用表ID
    **默认取值：**
    不涉及
  items.[N].name
    string    规则名称
  items.[N].type
    string    **参数解释：**
    JS脚本反爬虫规则防护模式
    **约束限制：**
    不涉及
    **取值范围：**
     - anticrawler_except_url: 防护所有路径模式，在该模式下，查询的JS脚本反爬虫规则为排除的防护路径规则
     - anticrawler_specific_url: 防护指定路径模式，在该模式下，查询的JS脚本反爬虫规则为指定要防护的路径规则
    **默认取值：**
    anticrawler_except_url
  items.[N].timestamp
    integer    创建规则时间戳
  items.[N].status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  items.[N].priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "conditions": [
        {
          "category": "url",
          "contents": [
            "/test"
          ],
          "logic_operation": "contain"
        }
      ],
      "id": "c06ec2e5d93241a694fcd9e0312657a1",
      "name": "test",
      "policyid": "0681f69f94ac408e9688373e45a61fdb",
      "priority": 50,
      "status": 1,
      "timestamp": 1678931359146,
      "type": "anticrawler_except_url"
    }
  ],
  "total": 1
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
