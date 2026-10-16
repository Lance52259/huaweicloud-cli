# ListAvailabilityZones

返回租户创建LB时可使用的可用区集合列表情况。

- 默认情况下，会返回一个可用区集合。
在（如创建LB）设置可用区时，填写的可用区必须包含在可用区集合中、为这个可用区集合的子集。

- 如果传入了loadbalancer_id，则返回该负载均衡器所在集群的可用区集合

- 特殊场景下，部分客户要求负载均衡只能创建在指定可用区集合中，此时会返回客户定制的可用区集合。
返回可用区集合可能为一个也可能为多个，比如列表有两个可用区集合\[az1,az2\],\[az2,az3\]。
在创建负载均衡器时，可以选择创建在多个可用区，但所选的多个可用区必须同属于其中一个可用区集合，
如可以选az2和az3，但不能选择az1和az3。你可以选择多个可用区，只要这些可用区在一个子集中

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/availability-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    optional    string    query    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --public_border_group
    optional    string    query    **参数解释**：公网边界组。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ListAvailabilityZones/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  availability_zones.[N].[N].code
    string    **参数解释**：可用区唯一编码。
    
    **取值范围**：不涉及
  availability_zones.[N].[N].state
    string    **参数解释**：可用区状态。
    
    **取值范围**：ACTIVE。
  availability_zones.[N].[N].protocol.[N]
    array<string>    [**参数解释**：未售罄的LB规格类别。
    
    **取值范围**：L4 表示网络型LB未售罄；L7 表示应用型LB未售罄。](tag:hws,hws_hk,hws_eu,otc,tlf,ct,sbc,g42,hk_g42,mix,hk_sbc,hws_ocb,dt)
    [**参数解释**：LB规格类别。
    
    **取值范围**：L4 表示网络型LB；L7 表示应用型LB。](tag:ctc,cmcc,ocb,tm,srg,fcs,fcs_dt,hcso,hcso_dt,hk_vdf)
  availability_zones.[N].[N].public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
  availability_zones.[N].[N].category
    integer    **参数解释**：可用区子类型编码。该字段主要用于区分在边缘场景下，边缘AZ的类型。
    
    **取值范围**：0表示center，21表示homezone，41表示IES。
  availability_zones.[N].[N].spec_code
    string    **参数解释**：可用区的产品编码，用于控制台购买ELB前查询定价，仅边缘场景有效。
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": [
    [
      {
        "category": 0,
        "code": "az1",
        "protocol": [
          "L4",
          "L7"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 0,
        "code": "az2",
        "protocol": [
          "L4"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 0,
        "code": "az3",
        "protocol": [
          "L7"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 21,
        "code": "homezone.az0",
        "protocol": [
          "L4"
        ],
        "public_border_group": "homezone.azg",
        "spec_code": null,
        "state": "ACTIVE"
      }
    ]
  ],
  "request_id": "0d799435-259e-459f-b2bc-0beee06f6a77"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
