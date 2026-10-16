# ListDomainIPs

查询负载均衡器所有IP的域名解析配置信息，即负载均衡器的IP是否加入了域名解析，以及对应的域名。
注意：只返回启用的域名类型对应的配置。若只开启公网域名解析，则只返回该负载均衡器的公网IP的域名解析配置；若负载均衡器的公网域名解析和私网域名解析都没有开启，则该返回空列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/ips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --domain_name
    optional    array<string>    query    **参数解释**：当前IP地址关联的负载均衡实例域名。
    支持多值查询，查询条件格式：
    *domain_name=xxx&domain_name=xxx*。
    
    **约束限制**：
    - 如果IP为私网类型，则这里为负载均衡实例的私网域名。
    - 如果IP为公网类型，则这里为负载均衡实例的公网域名。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enable
    optional    boolean    query    **参数解释**：IP地址是否已加入到域名解析。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：已加入域名解析。
    - false：未加入域名解析。
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:loadbalancers:listDnsConfig权限。
    如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ip_address
    optional    array<string>    query    **参数解释**：IPv4或IPv6地址。
    支持多值查询，查询条件格式：
    *ip_address=xxx&ip_address=xxx*。
    
    **约束限制**：必须是当前负载均衡器绑定的私网地址或者公网地址。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --type
    optional    array<string>    query    **参数解释**：IP地址类型。
    支持多值查询，查询条件格式：
    *type=xxx&type=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - vip：私网IP。
    - eip：公网IP。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListDomainIPs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListDomainIPs/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  },
  "query": {
    "domain_name": [
      "value1"
    ],
    "enable": true,
    "enterprise_project_id": [
      "value1"
    ],
    "ip_address": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListDomainIPs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ips.[N].enable
    boolean    **参数解释**：IP地址是否已加入到域名解析。
    
    **取值范围**：
    - true：已加入域名解析。
    - false：未加入域名解析。
  ips.[N].ip_address
    string    **参数解释**：IPv4或IPv6地址。
    
    **约束限制**：必须是当前负载均衡器绑定的私网地址或者公网地址。
  ips.[N].type
    string    **参数解释**：IP地址类型。
    
    **取值范围**：
    - vip：私网IP。
    - eip：公网IP。
  ips.[N].domain_name
    string    **参数解释**：当前IP地址关联的负载均衡实例域名。
    
    **约束限制**：
    - 如果IP为私网类型，则这里为负载均衡实例的私网域名。
    - 如果IP为公网类型，则这里为负载均衡实例的公网域名。
  ips.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：不涉及
  ips.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：不涉及
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "created_at": "2026-01-29T06:57:26Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.example.com",
      "enable": true,
      "ip_address": "10.83.50.35",
      "type": "eip",
      "updated_at": "2026-01-29T06:57:26Z"
    },
    {
      "created_at": "2026-01-29T07:01:46Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
      "enable": true,
      "ip_address": "192.168.0.166",
      "type": "vip",
      "updated_at": "2026-01-29T07:01:46Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "7b8eec37-fd21-49ac-83d5-31e54fc052e8"
  },
  "request_id": "888189c3-06b0-4e37-bba9-9063e18a420e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
