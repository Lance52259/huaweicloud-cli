# CloneLoadbalancer

复制已有的负载均衡器实例。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/clone`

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
  --count
    optional    integer    body    **参数解释**：单次最大复制数量。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：1
  --target_loadbalancer_param.availability_zone_list.[N]
    optional    array<string>    body    **参数解释**：新实例所属可用区。
    
    **约束限制**：仅支持源ELB独享型复制场景设置该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时使用源ELB的availability_zone_list。
  --target_loadbalancer_param.elb_virsubnet_ids.[N]
    optional    array<string>    body    **参数解释**：新实例后端子网的网络ID。
    
    **约束限制**：
    - 仅支持源ELB独享型复制场景、源ELB共享型复制为独享型场景支持设置该字段。
    - 所选子网必须与源负载均衡器在同一个vpc内。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时使用源负载均衡器的后端子网。
  --target_loadbalancer_param.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不传时保持与源负载均衡器的企业项目一致。
  --target_loadbalancer_param.guaranteed
    optional    boolean    body    **参数解释**：新实例类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - false：复制为共享型实例，此时源ELB必须是共享型。
    - true：复制为独享型实例，源ELB可以是共享型或独享型。
    
    **默认取值**：
    - 源ELB是独享型复制场景默认为true。
    - 源ELB是共享型复制场景默认为false。
  --target_loadbalancer_param.ipv6_vip_address
    optional    string    body    **参数解释**：新实例的ipv6地址。
    
    **约束限制**：仅支持源ELB为独享型复制场景设置该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时随机分配ipv6_vip_virsubnet_id对应子网的可用IP地址。
  --target_loadbalancer_param.ipv6_vip_virsubnet_id
    optional    string    body    **参数解释**：新实例ipv6网络所属的子网网络ID。
    
    **约束限制**：
    - 仅支持源ELB独享型复制场景设置该字段。
    - 所选子网必须与源负载均衡器在同一个vpc内。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时使用源ELB的ipv6_vip_virsubnet_id。
  --target_loadbalancer_param.l4_flavor_id
    optional    string    body    **参数解释**：新实例4层规格。
    
    **约束限制**：仅支持源ELB独享型复制场景、源ELB共享型复制为独享型场景支持设置该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时保持与源负载均衡器的4层规格一致。
  --target_loadbalancer_param.l7_flavor_id
    optional    string    body    **参数解释**：新实例7层规格。
    
    **约束限制**：仅支持源ELB独享型复制场景、源ELB共享型复制为独享型场景支持设置该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时保持与源负载均衡器的7层规格一致。
  --target_loadbalancer_param.name
    optional    string    body    **参数解释**：新实例名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不传时使用源ELB名称加"-copy-{x}"的后缀作为新实例名称。{x}代表数字序号。
  --target_loadbalancer_param.reuse_pool
    optional    boolean    body    **参数解释**：新实例是否复用源ELB的后端服务器组。
    
    **约束限制**：
    - 设置为true时，需要开启后端服务器组的多实例挂载功能。
    - 请求参数enterprise_project_id使用与源ELB不同的其他企业项目时，该参数失效。
    - 仅源ELB独享型复制场景、源ELB共享型复制为独享型场景支持设置为true。
    
    **取值范围**：
    - false：新创建后端服务器组。
    - true：复用源ELB的后端服务器组。
    
    **默认取值**：false
  --target_loadbalancer_param.vip_address
    optional    string    body    **参数解释**：新实例的ipv4私网地址。
    
    **约束限制**：仅支持源ELB独享型复制场景、源ELB共享型复制为独享型场景支持设置该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时随机分配vip_subnet_cidr_id对应子网的可用IP地址。
  --target_loadbalancer_param.vip_subnet_cidr_id
    optional    string    body    **参数解释**：新实例所属子网的ipv4子网ID。
    
    **约束限制**：所选子网必须与源ELB在同一个vpc内。
    
    **取值范围**：不涉及
    
    **默认取值**：不传时使用源ELB的vip_subnet_cidr_id。
```

## 请求示例

1. 执行 `hcloud ELB CloneLoadbalancer/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CloneLoadbalancer/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "count": 1,
    "target_loadbalancer_param": {
      "availability_zone_list": [
        {}
      ],
      "elb_virsubnet_ids": [
        {}
      ],
      "enterprise_project_id": "value",
      "guaranteed": true,
      "ipv6_vip_address": "value",
      "ipv6_vip_virsubnet_id": "value",
      "l4_flavor_id": "value",
      "l7_flavor_id": "value",
      "name": "value",
      "reuse_pool": true,
      "vip_address": "value",
      "vip_subnet_cidr_id": "value"
    }
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CloneLoadbalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancer_list.[N].id
    string    **参数解释**：新实例的ID。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  job_id
    string    **参数解释**：实例复制任务ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3ccae6c1-615c-48b4-82b5-abfcdcb82849",
  "loadbalancer_list": [
    {
      "id": "00ac869a-16f2-4335-b40a-15f277604f18"
    }
  ],
  "request_id": "53013c36-751b-4687-9819-cc0bb609468c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
