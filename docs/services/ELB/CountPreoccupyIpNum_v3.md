# CountPreoccupyIpNum

计算以下几种场景的预占用IP数量：

- 计算创建LB所需IP数量：传入字段availability_zone_id，及可选字段l7_flavor_id、ip_target_enable、ip_version，不能传loadbalancer_id。
- 计算创建LB的第一个七层监听器后新增占用IP数量：传入loadbalancer_id，其他字段不传。
- 计算LB变更（规格变更或特性开启）新增占用IP数量：传入字段loadbalancer_id，及l7_flavor_id不为空或ip_target_enable为true。可以同时传入多个字段，表示同时进行多种变更所需要新增的占用IP数量。
- 计算共享型ELB升级为独享型ELB所需新增占用IP数量：传入sence、loadbalancer_id，其他字段不传。
- 计算ELB实例开启NAT64特性所需新增占用IP数量：传入nat64_enable、loadbalancer_id，其他字段不传。

注意：
- 计算出来的预占IP数大于等于最终实际占用的IP数。
- 只计算新增占用IP数量，不包含已占用的IP数。

[不支持传入l7_flavor_id。](tag:hcso,hk_vdf,srg,fcs)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/preoccupy-ip-num`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    array<string>    query    **参数解释**：计算创建AZ列表为availability_zone_id的负载均衡器实例的预占IP。
    
    **约束限制**：
    - 仅支持创建LB场景。
    - 传入loadbalancer_id时，该参数无效。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ip_target_enable
    optional    boolean    query    **参数解释**：IP类型后端转发开关。
    
    **约束限制**：仅支持创建LB、LB开启IP类型后端转发场景。
    
    **取值范围**：
    - 取值true表示计算创建开启IP类型后端转发的LB的预占IP数量，或开启IP类型后端转发所需要的新增预占IP数量。
    - 取值false表示计算创建不开启IP类型后端转发的LB的预占IP。
    - 不传等价false。
    
    **默认取值**：false
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --ip_version
    optional    integer    query    **参数解释**：负载均衡器IP地址类型，取值4、6 。
    
    **约束限制**：仅支持创建LB场景。
    
    **取值范围**：
    - 取值4表示计算创建支持IPv4地址的LB的预占IP。
    - 取值6表示计算创建支持IPv6地址的LB的预占IP。
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  --l7_flavor_id
    optional    string    query    **参数解释**：负载均衡器七层规格的ID。传入该字段表示计算创建该规格的LB的预占IP数量，或变更LB的原七层规格到该规格所需要的新增预占IP数量。
    
    **约束限制**：仅支持创建LB、变更LB规格场景。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持传入l7_flavor_id。](tag:hcso,hk_vdf,srg,fcs)
  --loadbalancer_id
    optional    string    query    **参数解释**：负载均衡器ID。计算LB变更或创建LB中的第一个七层监听器的新增预占IP。
    
    **约束限制**：仅支持变更LB规格、开启IP类型后端转发、开启/不开启地址转换功能、创建LB中的第一个七层监听器场景。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --nat64_enable
    optional    boolean    query    **参数解释**：开启地址转换。传入该字段表示计算创建LB及该LB下开启/不开启地址转换特性的监听器所需要的预占IP，或者指定LB创建开启/不开启地址转换特性的监听器所需要的新增预占IP。
    
    **约束限制**：
    - 仅支持计算ELB实例开启NAT64特性场景。
    
    **取值范围**：
    - true：开启地址转换特性。
    - false：不开启地址转换特性。
    
    **默认取值**：false
  --scene
    optional    string    query    **参数解释**：计算共享型升级为独享型ELB负载均衡器实例的所需预占IP。
    
    **约束限制**：
    - 仅支持共享型升级为独享型ELB场景。
    - 必须同时传入loadbalancer_id。
    
    **取值范围**：UPGRADE - 共享型升级为独享型ELB场景。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB CountPreoccupyIpNum/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CountPreoccupyIpNum/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": [
      "value1"
    ],
    "ip_target_enable": true,
    "ip_version": 1,
    "l7_flavor_id": "value",
    "loadbalancer_id": "value",
    "nat64_enable": true,
    "scene": "value"
  }
}
```

```bash
hcloud ELB CountPreoccupyIpNum/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  preoccupy_ip.total
    integer    **参数解释**：预占IP总数。
    
    **取值范围**：大于等于0整数。
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "preoccupy_ip": {
    "total": 20
  },
  "request_id": "63388ec8-fa3c-4c99-b9c8-d2c83b2a9a68"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
