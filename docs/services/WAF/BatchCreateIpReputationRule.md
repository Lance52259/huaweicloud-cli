# BatchCreateIpReputationRule

选中多个策略为这些策略批量添加威胁情报访问控制规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/ip-reputation`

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
  --action.category
    required    string    body    **参数解释：**
    动作类型
    **约束限制：**
    不涉及
    **取值范围：**
    - pass :放行
    - log ： 仅记录
    - block： 拦截
    **默认取值：**
    不涉及
  --name
    required    string    body    **参数解释：**
    规则名称
    **约束限制：**
    不涉及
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
  --tags.[N]
    required    array<string>    body    **参数解释：**
    标签项，具体的情报标识（如Google）
    **约束限制：**
    不涉及
    **取值范围：**
    - Dr.Peng
    - Google
    - Tencent
    - MeiTuan
    - HW
    - Amazon
    - AliCloud
    - Microsoft
    - VNET
    **默认取值：**
    不涉及
  --type
    required    string    body    **参数解释：**
    信誉类型（目前只支持idc）
    **约束限制：**
    不涉及
    **取值范围：**
    - idc 
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    规则描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateIpReputationRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateIpReputationRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value"
    },
    "description": "value",
    "name": "value",
    "policy_ids": [
      {}
    ],
    "tags": [
      {}
    ],
    "type": "value"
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
hcloud WAF BatchCreateIpReputationRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    规则ID，唯一标识该规则
    **约束限制：**
    同一个标签在多个规则中只能出现一次，即多个规则的标签列表不允许重合
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  policyid
    string    **参数解释：**
    所属防护策略ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    规则名称
    **约束限制：**
    长度范围：[1, 256]
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  policyname
    string    **参数解释：**
    所属策略名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  timestamp
    integer    **参数解释：**
    规则创建时间戳（毫秒级）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    规则描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    integer    **参数解释：**
    规则状态（1表示开启，0表示关闭）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  type
    string    **参数解释：**
    规则类型（如idc表示机房IP情报类型）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  tags.[N]
    array<string>    **参数解释：**
    标签列表，用于指定关联的情报标识，可通过ConfirmPolicyIpReputationMap接口查询；多个标识之间使用逗号","分隔
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  action.category
    string    **参数解释：**
    动作类型（如log表示仅记录）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "block"
  },
  "name": "dddd",
  "tags": [
    "HW",
    "Google"
  ],
  "type": "idc"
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
