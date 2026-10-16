# DeleteCustomRule

删除精准防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/waf/policy/{{policy_id}}/custom/{{rule_id}}`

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
  --rule_id
    required    string    path    **参数解释：**
    精准防护规则id，通过查询精准防护规则列表接口（ListCustomRules）获取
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
```

## 请求示例

```bash
hcloud WAF DeleteCustomRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  name
    string    规则名称
  policyid
    string    策略id
  description
    string    规则描述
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
  conditions.[N].category
    string    字段类型。可选值为：url、user-agent、ip、params、cookie、referer、header、request_line、method、reqeust
  conditions.[N].index
    string    子字段：
     - 字段类型为url、user-agent、ip、refer、request_line、method、reqeust时，不需要传index参数  
     - 字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  conditions.[N].logic_operation
    string    条件匹配逻辑
  conditions.[N].contents.[N]
    array<string>    条件匹配的内容
  conditions.[N].value_list_id
    string    引用表id。
  action.category
    string    操作类型。 
     - block：拦截
     - pass：放行 
     - log：仅记录
  action.followed_action_id
    string    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  action_mode
    boolean    预留参数，可忽略。
  priority
    integer    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
  timestamp
    integer    创建精准防护规则的
  time
    boolean    精准防护规则生效时间: 
    - false：表示该规则立即生效
    - true：表示自定义生效时间
  start
    integer    精准防护规则生效的起始时间戳（秒）。当time=true，才会返回该参数。
  terminal
    integer    精准防护规则生效的终止时间戳（秒）。当time=true，才会返回该参数。
  producer
    integer    规则创建对象，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "block"
  },
  "action_mode": false,
  "conditions": [
    {
      "category": "header",
      "content": [
        "demo"
      ],
      "index": "demo",
      "logic_operation": "contain"
    }
  ],
  "description": "",
  "id": "2a3caa2bc9814c09ad73d02e3485b4a4",
  "policyid": "1f016cde588646aca3fb19f277c44d03",
  "priority": 50,
  "status": 1,
  "time": false,
  "timestamp": 1656495488880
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
