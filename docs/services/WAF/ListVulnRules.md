# ListVulnRules

查询Web防护漏洞情报

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/vulnerability/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    语言类型
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn 中文
    - en-us 英文
    **默认取值：**
    zh-cn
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
  --from
    optional    integer    query    **参数解释：**
    起始时间（13位毫秒时间戳），需要和to同时使用。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    分页查询的单页返回数量，控制每次请求返回的记录条数。
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 1000]
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始位置，表示从第几条记录开始返回
    **约束限制：**
    不涉及
    **取值范围：**
    [0,2147483645]
    **默认取值：**
    0
  --to
    optional    integer    query    **参数解释：**
    结束时间（13位毫秒时间戳），需要和from同时使用。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListVulnRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListVulnRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "to": 1
  }
}
```

```bash
hcloud WAF ListVulnRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].vulnerability_id
    string    漏洞编号
  [N].description
    string    漏洞描述
  [N].rule_ids.[N]
    array<string>    可防护的规则ID列表
  [N].create_time
    integer    漏洞情报创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "create_time": 0,
    "description": "description_a076185391e2",
    "rule_ids": [
      "rule_ids_5c3538f51631"
    ],
    "vulnerability_id": "vulnerability_id_e43ac72f21d8"
  }
]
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
