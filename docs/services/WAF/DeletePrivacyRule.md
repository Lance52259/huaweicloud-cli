# DeletePrivacyRule

删除隐私屏蔽防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/waf/policy/{{policy_id}}/privacy/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    策略id，唯一标识一条防护策略，可从"查询防护策略列表"(ListPolicy)接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rule_id
    required    string    path    **参数解释：**
    隐私屏蔽规则id，您可以通过调用查询隐私屏蔽规则列表（ListPrivacyRule）获取规则id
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
hcloud WAF DeletePrivacyRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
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
  description
    string    规则描述，可选参数，设置该规则的备注信息。
  status
    integer    规则状态，0：关闭，1：开启
  url
    string    隐私屏蔽规则防护的url，需要填写标准的url格式，例如/admin/xxx或者/admin/\*,以"\*"号结尾代表路径前缀
  category
    string    屏蔽字段 
     - Params：请求参数 
     - Cookie：根据Cookie区分的Web访问者 
     - Header：自定义HTTP首部 
     - Form：表单参数
  index
    string    屏蔽字段名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "cookie",
  "description": "demo",
  "id": "97e4d35f375f4736a21cccfad77613eb",
  "index": "demo1",
  "policyid": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "status": 1,
  "timestamp": 1650533191385,
  "url": "/demo"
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
