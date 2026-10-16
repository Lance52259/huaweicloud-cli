# ListWhiteblackipPolicyRules

查询所有策略黑白名单防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/rule/whiteblackip`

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
    1000
  --policyids
    optional    string    query    **参数解释：**
    策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListWhiteblackipPolicyRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListWhiteblackipPolicyRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1,
    "policyids": "value"
  }
}
```

```bash
hcloud WAF ListWhiteblackipPolicyRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    黑白名单规则条数
  items.[N].id
    string    规则id
  items.[N].name
    string    黑白名单规则名称
  items.[N].policyid
    string    策略id
  items.[N].timestamp
    integer    创建规则的时间戳（毫秒）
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
  items.[N].addr
    string    Ip/Ip段
  items.[N].white
    integer    防护动作：
     - 0 拦截
     - 1 放行
     - 2 仅记录
  items.[N].ip_group.id
    string    Ip地址组id，在新增Ip地址组时系统自动生成的唯一标识
  items.[N].ip_group.name
    string    Ip地址组名
  items.[N].ip_group.size
    integer    Ip地址组中包含Ip/Ip段的数量
  items.[N].time_mode
    string    生效模式，默认为permanent（立即生效）
  items.[N].start
    integer    规则生效的开始时间，生效模式为自定义时，此字段才有效
  items.[N].terminal
    integer    规则生效的结束时间，生效模式为自定义时，此字段才有效
  size
    integer    ip地址总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "size": 12,
  "total": 3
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
