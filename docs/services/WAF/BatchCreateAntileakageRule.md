# BatchCreateAntileakageRule

选中多个策略为这些策略批量添加防敏感信息泄漏规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/antileakage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --policyids
    optional    string    query    **参数解释：**
    添加规则的策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --category
    required    string    body    类别（响应码：code，敏感信息：sensitive）
  --contents.[N]
    required    array<string>    body    规则内容（http状态码：400 、401、402 、 403 、404 、 405 、500 、501 、502 、503、 504 、507；手机：phone、身份证号：id_card、邮箱：email）
  --policy_ids.[N]
    required    array<string>    body    **参数解释：**
    添加规则的策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不能为空
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --url
    required    string    body    规则应用的url
  --action.category
    optional    string    body    操作类型。 
     - block：过滤。 
     - log：仅记录
  --description
    optional    string    body    规则描述
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateAntileakageRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateAntileakageRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value"
    },
    "category": "value",
    "contents": [
      {}
    ],
    "description": "value",
    "policy_ids": [
      {}
    ],
    "url": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policyids": "value"
  }
}
```

```bash
hcloud WAF BatchCreateAntileakageRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  policyid
    string    策略id
  url
    string    规则应用的url
  category
    string    类别（响应码：code，敏感信息：sensitive）
  contents.[N]
    array<string>    内容
  timestamp
    integer    创建规则时间戳
  description
    string    描述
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
  action.category
    string    操作类型。 
     - block：过滤。 
     - log：仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "block"
  },
  "category": "sensitive",
  "contents": [
    "id_card"
  ],
  "description": "dddd",
  "policyid": "1f973acecb6c4be9af36e18716cb0e41",
  "status": 1,
  "timestamp": 1761120154201,
  "url": "/ddd"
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
