# ShowQuota

查询指定项目中负载均衡相关的各类资源的当前配额。接口返回只包含总配额，不包含已使用配额。若需要查询已使用配额，可使用查询配额使用详情（GET /v3/{project_id}/elb/quotas/details）接口。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ELB ShowQuota/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  quota.project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  quota.loadbalancer
    integer    **参数解释**：负载均衡器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.certificate
    integer    **参数解释**：证书配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.listener
    integer    **参数解释**：监听器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.l7policy
    integer    **参数解释**：转发策略配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.condition_per_policy
    integer    **参数解释**：单个转发策略下所有转发规则的condition总数配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.pool
    integer    **参数解释**：后端服务器组配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.healthmonitor
    integer    **参数解释**：健康检查配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.member
    integer    **参数解释**：后端服务器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.members_per_pool
    integer    **参数解释**：单个pool下的member的配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.listeners_per_pool
    integer    **参数解释**：单个pool关联的监听器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.ipgroup
    integer    **参数解释**：IP地址组配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  quota.ipgroup_bindings
    integer    **参数解释**：单个IP地址组可以关联的监听器数量配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  quota.ipgroup_max_length
    integer    **参数解释**：单个监听器下关联的所有IP地址组的ip列表中的IP总数不能超过ipgroup_max_length。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  quota.ipgroups_per_listener
    integer    **参数解释**：单个监听器下的IP地址组配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.security_policy
    integer    **参数解释**：自定义安全策略配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  quota.listeners_per_loadbalancer
    integer    **参数解释**：单个LB实例下的监听器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
    
    > 当前单个LB下监听器配额实际未限制，但建议不要超过默认配额。
  quota.pools_per_l7policy
    integer    **参数解释**：单个转发策略下的后端服务器组配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.l7policies_per_listener
    integer    **参数解释**：单个监听器下的转发策略配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.free_instance_members_per_pool
    integer    **参数解释**：单个pool实例下的免费member配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
  quota.free_instance_listeners_per_loadbalancer
    integer    **参数解释**：单个LB实例下的免费监听器配额。
    
    **取值范围**：
    - 大于等于0：表示当前配额数量。
    - -1：表示无配额限制。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota": {
    "certificate": -1,
    "condition_per_policy": 10,
    "free_instance_listeners_per_loadbalancer": 5,
    "free_instance_members_per_pool": 10,
    "healthmonitor": -1,
    "ipgroup": 1000,
    "ipgroup_bindings": 50,
    "ipgroup_max_length": 300,
    "ipgroups_per_listener": 2,
    "l7policies_per_listener": 100,
    "l7policy": 2000,
    "listener": 1500,
    "listeners_per_loadbalancer": 50,
    "listeners_per_pool": 50,
    "loadbalancer": 100000,
    "member": 10000,
    "members_per_pool": 1000,
    "pool": 5000,
    "pools_per_l7policy": 5,
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "security_policy": 50
  },
  "request_id": "c6f3d7fe99bb1d8aa29e148097dab0d0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
