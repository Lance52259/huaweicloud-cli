# ListQuotaDetails

查询负载均衡服务相关的各类资源的当前配额和已使用配额。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/quotas/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --quota_key
    optional    array<string>    query    **参数解释**：配额类型。支持多值查询，查询条件格式：quota_key=xxx&quota_key=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - loadbalancer：负载均衡器配额。
    - listener：监听器配额。
    - ipgroup：IP地址组配额。
    - pool：后端服务器组配额。
    - member：后端服务器配额。
    - healthmonitor：健康检查配额。
    - l7policy：转发策略配额。
    - certificate：证书配额。
    - security_policy：自定义安全策略配额。
    - listeners_per_loadbalancer：单个LB实例下的监听器配额。
    - listeners_per_pool：单个pool关联的监听器配额。
    - members_per_pool：单个pool下的member的配额。
    - condition_per_policy：单个转发策略下所有转发规则的condition总数配额。
    - ipgroup_bindings：单个IP地址组可以关联的监听器数量配额。
    - ipgroup_max_length：单个监听器下关联的所有IP地址组的ip列表中的IP总数不能超过ipgroup_max_length。
    - ipgroups_per_listener：单个监听器下的IP地址组配额。
    - pools_per_l7policy：单个转发策略下的后端服务器组配额。
    - l7policies_per_listener：单个监听器下的转发策略配额。
    - free_instance_members_per_pool：单个pool实例下的免费member配额。
    - free_instance_listeners_per_loadbalancer：单个LB实例下的免费监听器配额。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListQuotaDetails/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListQuotaDetails/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "quota_key": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListQuotaDetails/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  quotas.[N].quota_key
    string    **参数解释**：配额类型。
    
    **取值范围**：
    - loadbalancer：负载均衡器配额。
    - listener：监听器配额。
    - ipgroup：IP地址组配额。
    - pool：后端服务器组配额。
    - member：后端服务器配额。
    - healthmonitor：健康检查配额。
    - l7policy：转发策略配额。
    - certificate：证书配额。
    - security_policy：自定义安全策略配额。
    - listeners_per_loadbalancer：单个LB实例下的监听器配额。
    - listeners_per_pool：单个pool关联的监听器配额。
    - members_per_pool：单个pool下的member的配额。
    - condition_per_policy：单个转发策略下所有转发规则的condition总数配额。
    - ipgroup_bindings：单个IP地址组可以关联的监听器数量配额。
    - ipgroup_max_length：单个监听器下关联的所有IP地址组的ip列表中的IP总数不能超过ipgroup_max_length。
    - ipgroups_per_listener：单个监听器下的IP地址组配额。
    - pools_per_l7policy：单个转发策略下的后端服务器组配额。
    - l7policies_per_listener：单个监听器下的转发策略配额。
    - free_instance_members_per_pool：单个pool实例下的免费member配额。
    - free_instance_listeners_per_loadbalancer：单个LB实例下的免费监听器配额。
  quotas.[N].quota_limit
    integer    **参数解释**：总配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quotas.[N].used
    integer    **参数解释**：已使用配额。
    
    **取值范围**：大于等于0。
  quotas.[N].unit
    string    **参数解释**：配额单位。
    
    **取值范围**：count，表示个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota_key": "members_per_pool",
      "quota_limit": 1000,
      "unit": "count",
      "used": 992
    },
    {
      "quota_key": "security_policy",
      "quota_limit": 50,
      "unit": "count",
      "used": 11
    },
    {
      "quota_key": "ipgroup_max_length",
      "quota_limit": 300,
      "unit": "count",
      "used": 3
    },
    {
      "quota_key": "listener",
      "quota_limit": 1500,
      "unit": "count",
      "used": 803
    },
    {
      "quota_key": "pool",
      "quota_limit": 5000,
      "unit": "count",
      "used": 1009
    },
    {
      "quota_key": "certificate",
      "quota_limit": -1,
      "unit": "count",
      "used": 608
    },
    {
      "quota_key": "loadbalancer",
      "quota_limit": 100000,
      "unit": "count",
      "used": 752
    },
    {
      "quota_key": "ipgroup",
      "quota_limit": 1000,
      "unit": "count",
      "used": 11
    },
    {
      "quota_key": "ipgroup_bindings",
      "quota_limit": 50,
      "unit": "count",
      "used": 2
    },
    {
      "quota_key": "member",
      "quota_limit": 10000,
      "unit": "count",
      "used": 3022
    },
    {
      "quota_key": "listeners_per_loadbalancer",
      "quota_limit": 50,
      "unit": "count",
      "used": 0
    },
    {
      "quota_key": "l7policy",
      "quota_limit": 2000,
      "unit": "count",
      "used": 148
    },
    {
      "quota_key": "healthmonitor",
      "quota_limit": -1,
      "unit": "count",
      "used": 762
    },
    {
      "quota_key": "ipgroups_per_listener",
      "quota_limit": 10,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "pools_per_l7policy",
      "quota_limit": 100,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "l7policies_per_listener",
      "quota_limit": 100,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "free_instance_members_per_pool",
      "quota_limit": 50,
      "unit": "count",
      "used": 17
    },
    {
      "quota_key": "free_instance_listeners_per_loadbalancer",
      "quota_limit": 10,
      "unit": "count",
      "used": 4
    }
  ],
  "request_id": "a396ad8e282d69d1afec6d437fe93c2d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
