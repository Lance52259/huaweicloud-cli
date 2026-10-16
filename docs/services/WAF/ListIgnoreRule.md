# ListIgnoreRule

查询全局白名单(原误报屏蔽)规则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{policy_id}}/ignore`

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
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    10
```

## 请求示例

1. 执行 `hcloud WAF ListIgnoreRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListIgnoreRule --skeleton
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
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud WAF ListIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    该策略下全局白名单规则数量
  items.[N].id
    string    规则id
  items.[N].policyid
    string    该规则属于的防护策略的id
  items.[N].timestamp
    integer    创建规则的时间戳
  items.[N].description
    string    规则描述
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
  items.[N].url
    string    误报规则屏蔽路径，仅在mode为0的状态下有该字段
  items.[N].rule
    string    被屏蔽检测的规则类型或规则ID
  items.[N].mode
    integer    版本号，0代表v1旧版本，1代表v2新版本；mode为0时，不存在conditions和multi_conditions字段，存在url和url_logic字段；mode为1时，不存在url和url_logic字段，存在conditions或multi_conditions字段，具体以实际返回结果为准
  items.[N].url_logic
    string    匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  items.[N].conditions.[N].category
    string    字段类型，可选值有ip、url、params、cookie、header
  items.[N].conditions.[N].contents.[N]
    array<string>    内容,数组长度限制为1，内容格式根据字段类型变化，例如，字段类型为ip时，contents内容格式需为ip地址或ip地址段；字段类型为url时，contents内容格式需为标准url格式；字段类型为params、cookie、header时，内容的格式不做限制
  items.[N].conditions.[N].logic_operation
    string    匹配逻辑，匹配逻辑根据字段类型变化，字段类型为ip时，匹配逻辑支持（equal：等于，not_equal：不等于），字段类型为url、header、params、cookie时，匹配逻辑支持（equal：等于，not_equal：不等于，contain：包含，not_contain：不包含，prefix：前缀为，not_prefix：前缀不为，suffix：后缀为，not_suffix：后缀不为，regular_match：正则匹配，regular_not_match：正则不匹配）
  items.[N].conditions.[N].check_all_indexes_logic
    integer    字段类型为url或ip时不存在check_all_indexes_logic字段，其它情况下（1：检查所有子字段，2：检查任意子字段，null：使用自定义子字段）
  items.[N].conditions.[N].index
    string    字段类型为ip且子字段为客户端ip时，不存在index参数；子字段类型为X-Forwarded-For时，值为x-forwarded-for，字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  items.[N].domain.[N]
    array<string>    防护域名或防护网站
  items.[N].advanced.index
    string    字段类型，支持的字段类型有：Params、Cookie、Header、Body、Multipart。 
     - 当选择“Params”、“Cookie”或者“Header”字段时，可以配置“全部”或根据需求配置子字段 
     - 当选择“Body”或“Multipart”字段时，可以配置“全部”
  items.[N].advanced.contents.[N]
    array<string>    指定字段类型的子字段，默认值为“全部”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "conditions": [
        {
          "category": "ip",
          "contents": [
            "x.x.x.x"
          ],
          "logic_operation": "equal"
        }
      ],
      "description": "demo",
      "domain": [
        "we.test.418lab.cn"
      ],
      "id": "40484384970948d79fffe4e4ae1fc54d",
      "mode": 1,
      "policyid": "f385eceedf7c4c34a4d1def19eafbe85",
      "rule": "091004",
      "status": 1,
      "timestamp": 1650512535222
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
### 错误响应示例（HTTP 403）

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
