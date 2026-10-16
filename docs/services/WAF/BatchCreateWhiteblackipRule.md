# BatchCreateWhiteblackipRule

选中多个策略为这些策略批量添加黑白名单防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/whiteblackip`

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
  --name
    required    string    body    **参数解释：**
    规则名称
    **约束限制：**
    长度范围：[1, 256]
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
  --white
    required    integer    body    **参数解释：**
    防护动作
    **约束限制：**
    不涉及
    **取值范围：**
     - 0 拦截
     - 1 放行 
     - 2 仅记录
    **默认取值：**
    不涉及
  --addr
    optional    string    body    **参数解释：**
    ip地址，需要输入标准的ip地址或地址段，例如：42.123.120.66或42.123.120.0/16
    **约束限制：**
    参数“addr”和“ip_group_id”必须存在一个，同时存在时以参数“addr”为准
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    黑白名单规则描述
  --ip_group_id
    optional    string    body    **参数解释：**
    Ip地址组id，可在控制台中对象管理->地址组管理中添加
    **约束限制：**
    参数“addr”和“ip_group_id”必须存在一个，同时存在时以参数“addr”为准
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --start
    optional    integer    body    规则生效开始时间，生效模式为自定义时，此字段才有效，请输入时间戳
  --terminal
    optional    integer    body    规则生效结束时间，生效模式为自定义时，此字段才有效，请输入时间戳
  --time_mode
    optional    string    body    **参数解释：**
    生效模式
    **约束限制：**
    不涉及
    **取值范围：**
    - permanent 立即生效
    - customize 自定义生效
    **默认取值：**
    permanent
```

## 请求示例

1. 执行 `hcloud WAF BatchCreateWhiteblackipRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchCreateWhiteblackipRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "addr": "value",
    "description": "value",
    "ip_group_id": "value",
    "name": "value",
    "policy_ids": [
      {}
    ],
    "start": 1,
    "terminal": 1,
    "time_mode": "value",
    "white": 1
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
hcloud WAF BatchCreateWhiteblackipRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则id
  name
    string    黑白名单规则名称
  policyid
    string    策略id
  addr
    string    黑白名单ip地址，需要输入标准的ip地址或地址段，例如：42.123.120.66或42.123.120.0/16
  white
    integer    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
  time_mode
    string    生效模式，默认为permanent（立即生效）
  start
    integer    规则生效开始时间，生效模式为自定义时，此字段才有效
  terminal
    integer    规则生效结束时间，生效模式为自定义时，此字段才有效
  ip_group.id
    string    Ip地址组id，在新增Ip地址组时系统自动生成的唯一标识
  ip_group.name
    string    Ip地址组名
  ip_group.size
    integer    Ip地址组中包含Ip/Ip段的数量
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
  description
    string    规则描述
  timestamp
    integer    创建规则的时间戳,13位毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "addr": "192.168.1.0/24,192.168.2.0/24",
  "id": "wbip-rule-001",
  "ip_group": {
    "id": "ip-group-001",
    "name": "办公网IP组"
  },
  "name": "办公网IP放行规则",
  "policyid": "policy-wbip-202406",
  "status": 1,
  "time_mode": "permanent",
  "timestamp": 1717248000000,
  "white": 1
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
