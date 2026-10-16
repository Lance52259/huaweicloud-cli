# UpdateIpGroup

修改ip地址组

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/ip-group/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释：**
    ip地址组id，可从查询地址组列表(ListIpGroup)接口中获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action
    optional    string    query    **参数解释：**
    修改ip地址组时，此为必传字段
    **约束限制：**
    不涉及
    **取值范围：**
    - add 添加
    - delete 删除
    - update 修改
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
  --ips
    required    string    body    **参数解释：**
    以逗号分隔的ip或ip段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    地址组描述
  --ip_remarks.{*}
    optional    string    body    **参数解释：**
    ip或ip段的备注
    **约束限制：**
    key必须是ips中包含的单个ip或ip段
    **取值范围：**
    value必须匹配正则：[^<>]{0,64}
    **默认取值：**
    不涉及
  --name
    optional    string    body    地址组名称
```

## 请求示例

1. 执行 `hcloud WAF UpdateIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateIpGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ip_remarks": {
      "{*}": "value"
    },
    "ips": "value",
    "name": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    地址组id
  name
    string    地址组名称
  ips
    string    地址组ip（以逗号分隔的ip或ip段）
  ip_remarks.{*}
    string    ip或ip段的备注
  size
    integer    地址组长度
  rules.[N].rule_id
    string    规则id
  rules.[N].rule_name
    string    规则名称
  rules.[N].policy_id
    string    策略id
  rules.[N].policy_name
    string    策略名称
  description
    string    地址组描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "",
  "id": "c36e896b18ee486a81026fce8e69fb1a",
  "ip_remarks": {
    "119.11.22.36": "demo"
  },
  "ips": "119.11.22.36",
  "name": "demo",
  "rules": [],
  "size": 1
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
