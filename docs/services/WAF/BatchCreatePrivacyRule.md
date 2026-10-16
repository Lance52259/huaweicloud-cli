# BatchCreatePrivacyRule

选中多个策略为这些策略批量添加隐私屏蔽防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/privacy`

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
    策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --category
    required    string    body    **参数解释：**
    屏蔽字段
    **约束限制：**
    不涉及
    **取值范围：**
     - params: 请求参数
     - cookie: 根据Cookie区分的Web访问者
     - header: 自定义HTTP首部
     - form: 表单参数
    **默认取值：**
    不涉及
  --index
    required    string    body    **参数解释：**
    屏蔽字段名，被屏蔽的字段将不会出现在日志中
    **约束限制：**
    长度不能超过2048字节
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
    required    string    body    **参数解释：**
    隐私屏蔽规则防护的url，需要填写标准的url格式，例如/admin/xxx或者/admin/\*，以"\*"结尾的路径前缀表示一个通配符，用于匹配该路径前缀下的所有子路径。例如，如果你有一个路径前缀/admin/，那么它将匹配所有以/admin/开头的URL路径。将url的参数设置为/admin/\*，所有以/admin/开头的URL路径都会被该规则所覆盖
    **约束限制：**
    标准URL字符串或者URL前缀匹配字符串
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    规则描述，可选参数，设置该规则的备注信息。
```

## 请求示例

1. 执行 `hcloud WAF BatchCreatePrivacyRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreatePrivacyRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "description": "value",
    "index": "value",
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
hcloud WAF BatchCreatePrivacyRule --cli-profile=profileName --cli-jsonInput=request.json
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
  timestamp
    integer    创建规则的时间，格式为13位毫秒时间戳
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
  url
    string    隐私屏蔽规则防护的url，需要填写标准的url格式，例如/admin/xxx或者/admin/\*,以"\*"号结尾代表路径前缀
  category
    string    **参数解释：**
    屏蔽字段
    **约束限制：**
    不涉及
    **取值范围：**
     - params: 请求参数
     - cookie: 根据Cookie区分的Web访问者
     - header: 自定义HTTP首部
     - form: 表单参数
    **默认取值：**
    不涉及
  index
    string    屏蔽字段名，根据“屏蔽字段”设置字段名，被屏蔽的字段将不会出现在日志中。
  description
    string    规则描述，可选参数，设置该规则的备注信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "params",
  "description": "",
  "id": "id",
  "index": "dd",
  "policyid": "policyid1",
  "status": 1,
  "timestamp": 1761124539995,
  "url": "/dddd"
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
