# UpdateGeoipRule

更新地理位置控制防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/geoip/{{rule_id}}`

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
    地理位置控制防护规则id，规则id从查询地理位置控制防护规则列表（ListGeoipRule）接口获取，响应体的id字段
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
  --geoip
    required    string    body    地理位置封禁区域，选择区域对应的字母代号，可通过ShowPolicyGeoipMap接口查询支持的区域
  --white
    required    integer    body    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
  --description
    optional    string    body    描述
  --name
    optional    string    body    地理位置控制规则名称
```

## 请求示例

1. 执行 `hcloud WAF UpdateGeoipRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateGeoipRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "geoip": "value",
    "name": "value",
    "white": 1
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

```bash
hcloud WAF UpdateGeoipRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  name
    string    地理位置控制规则名称
  description
    string    描述
  policyid
    string    策略id
  geoip
    string    地理位置封禁区域
  white
    integer    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "demo",
  "geoip": "BJ|Afghanistan",
  "id": "02dafa406c4941368a1037b020f15a53",
  "name": "demo",
  "policyid": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "white": 0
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
