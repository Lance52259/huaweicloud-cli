# ListFlavors

查询当前局点可用的负载均衡器规格。用于在创建独享型负载均衡器时指定4层或7层规格。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    array<integer>    query    **参数解释**：可用区子类型编码。该字段主要用于区分在边缘场景下，边缘AZ的类型。
    支持多值查询，查询条件格式：*category=xxx&category=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：0表示center，21表示homezone，41表示IES。
    
    **默认取值**：不涉及
  --flavor_sold_out
    optional    boolean    query    **参数解释**：[是否售罄。](tag:hws)[是否无法购买该规格的LB。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：[已售罄，将](tag:hws)无法购买该规格的LB。
    - false：[未售罄，](tag:hws)可购买该规格的LB。
    
    **默认取值**：不涉及
  --id
    optional    array<string>    query    **参数解释**：规格ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --list_all
    optional    boolean    query    **参数解释**：是否查询当前租户所有的弹性上限规格。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：查询当前租户所有的弹性上限规格（l4_elastic_max、l7_elastic_max）。
    - false：查询租户弹性上限规格中最大的规格（l4类型优先比较cps指标，然后是带宽；l7类型优先比较https cps指标然后是qps指标）。
    
    **默认取值**：不涉及
  --loadbalancer_type
    optional    array<string>    query    **参数解释**：负载均衡器类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - gateway 表示网关类型负载均衡器。
    - null 表示其他非网关类型负载均衡器。
    
    **默认取值**：不涉及
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：规格名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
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
  --public_border_group
    optional    array<string>    query    **参数解释**：公网边界组。
    支持多值查询，查询条件格式：*public_border_group=xxx&public_border_group=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    **默认取值**：不涉及
  --shared
    optional    boolean    query    **参数解释**：是否查询公共规格。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true表示查询公共规格，所有租户可见的规格。
    - false表示查询私有规格，当前仅租户可见的规格。
    
    **默认取值**：不涉及
  --type
    optional    array<string>    query    **参数解释**：规格类别。
    支持多值查询，查询条件格式：*type=xxx&type=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - L4和L7 表示四层网络型和七层应用型flavor。
    - gwlb 表示网关型LB的flavor。
    - L4_elastic和L7_elastic 表示弹性扩缩容实例的下限规格。
    - L4_elastic_max、L7_elastic_max和gwlb_elastic_max 表示弹性扩缩容实例的上限规格。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListFlavors/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListFlavors/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": [
      "value1"
    ],
    "flavor_sold_out": true,
    "id": [
      "value1"
    ],
    "limit": 1,
    "list_all": true,
    "loadbalancer_type": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "public_border_group": [
      "value1"
    ],
    "shared": true,
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListFlavors/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    **参数解释**：规格ID。
    
    **取值范围**：不涉及
  flavors.[N].info.connection
    integer    **参数解释**：最大并发连接数。单位：个。
    
    **取值范围**：不涉及
  flavors.[N].info.cps
    integer    **参数解释**：每秒新建连接数。单位：个。
    
    **取值范围**：不涉及
  flavors.[N].info.tls_connection
    integer    **参数解释**：tls最大并发连接数。单位：个。
    
    **取值范围**：不涉及
  flavors.[N].info.tls_cps
    integer    **参数解释**：tls每秒新建连接数。单位：个。
    
    **取值范围**：不涉及
  flavors.[N].info.qps
    integer    **参数解释**：每秒查询速率。单位：个。仅7层LB有该指标。
    
    **取值范围**：不涉及
  flavors.[N].info.bandwidth
    integer    **参数解释**：带宽。单位：Kbit/s。
    
    **取值范围**：不涉及
  flavors.[N].info.lcu
    integer    **参数解释**：当前flavor对应的lcu数量。单位：个。
    
    **取值范围**：不涉及
    
    > LCU是用来衡量独享型ELB处理性能综合指标，LCU值越大，性能越好。
  flavors.[N].info.https_cps
    integer    **参数解释**：https新建连接数，仅7层LB有该指标。单位：个。
    
    **取值范围**：不涉及
  flavors.[N].name
    string    **参数解释**：规格名称。
    
    **取值范围**：
    [网络型有如下规格：
      - L4_flavor.elb.s1.small: 小型 I
      - L4_flavor.elb.s2.small: 小型 II
      - L4_flavor.elb.s1.medium: 中型 I
      - L4_flavor.elb.s2.medium: 中型 II
      - L4_flavor.elb.s1.large: 大型 I
      - L4_flavor.elb.s2.large: 大型 II
      - L4_flavor.elb.pro.max: 四层弹性规格
    
    应用型有如下规格：
      - L7_flavor.elb.s1.small: 小型 I
      - L7_flavor.elb.s2.small: 小型 II
      - L7_flavor.elb.s1.medium: 中型 I
      - L7_flavor.elb.s2.medium: 中型 II
      - L7_flavor.elb.s1.large: 大型 I
      - L7_flavor.elb.s2.large: 大型 II
      - L7_flavor.elb.s1.extra-large: 超大型 I
      - L7_flavor.elb.s2.extra-large: 超大型 II
      - L7_flavor.elb.pro.max: 七层弹性规格](tag:hws,hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
    
    [网络型有如下规格：
      - L4_flavor.elb.s1.small: 小型 I
      - L4_flavor.elb.s2.small: 小型 II
      - L4_flavor.elb.s1.medium: 中型 I
      - L4_flavor.elb.s2.medium: 中型 II
      - L4_flavor.elb.s1.large: 大型 I
      - L4_flavor.elb.s2.large: 大型 II
      - L4_flavor.elb.pro.max: 四层弹性规格
    
    应用型有如下规格：
      - L7_flavor.elb.s1.small: 小型 I
      - L7_flavor.elb.s2.small: 小型 II
      - L7_flavor.elb.s1.medium: 中型 I
      - L7_flavor.elb.s2.medium: 中型 II
      - L7_flavor.elb.s1.large: 大型 I
      - L7_flavor.elb.s2.large: 大型 II
      - L7_flavor.elb.pro.s1.small：弹性规格小型I。已不支持，请勿使用。
      - L7_flavor.elb.pro.s1.medium：弹性规格中型I。已不支持，请勿使用。
      - L7_flavor.elb.pro.s1.large：弹性规格大型I。已不支持，请勿使用。
      - L7_flavor.elb.pro.max: 七层弹性规格](tag:dt,hcso_dt)
  flavors.[N].shared
    boolean    **参数解释**：是否公共规格。
    
    **取值范围**：
    - true表示公共规格，所有租户可见。
    - false表示私有规格，为当前租户所有。
  flavors.[N].project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  flavors.[N].type
    string    **参数解释**：规格类别。
    
    **取值范围**：
      - L4和L7 表示四层网络型和七层应用型flavor。
      - gwlb 表示网关型LB的flavor。
      - L4_elastic和L7_elastic 表示弹性扩缩容实例的下限规格。已废弃，请勿使用。
      - L4_elastic_max、L7_elastic_max和gwlb_elastic_max表示弹性扩缩容实例的上限规格。
  flavors.[N].flavor_sold_out
    boolean    **参数解释**：[是否售罄。](tag:hws)[是否无法购买该规格的LB。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **取值范围**：
    - true：[已售罄，将](tag:hws)无法购买该规格的LB。
    - false：[未售罄，](tag:hws)可购买该规格的LB。
  flavors.[N].public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
  flavors.[N].category
    integer    **参数解释**：可用区子类型编码。该字段主要用于区分在边缘场景下，边缘AZ的类型。
    
    **取值范围**：0表示center，21表示homezone，41表示IES。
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
  "flavors": [
    {
      "category": 0,
      "flavor_sold_out": false,
      "id": "037418d4-8c9e-40b8-9e54-70ff4848fd82",
      "info": {
        "bandwidth": 50000,
        "connection": 200000,
        "cps": 2000,
        "https_cps": 200,
        "lcu": 10,
        "qps": 4000
      },
      "name": "L7_flavor.elb.s1.small",
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "public_border_group": "center",
      "shared": true,
      "type": "L7"
    },
    {
      "category": 0,
      "flavor_sold_out": false,
      "id": "03925294-4ae2-4cdb-b912-cf171e782095",
      "info": {
        "bandwidth": 100000,
        "connection": 1000000,
        "cps": 20000,
        "lcu": 20
      },
      "name": "L4_flavor.elb.s2.small",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "public_border_group": "center",
      "shared": true,
      "type": "L4"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "03925294-4ae2-4cdb-b912-cf171e782095",
    "previous_marker": "037418d4-8c9e-40b8-9e54-70ff4848fd82"
  },
  "request_id": "01e84c2750b7217e5903b3d3bc9a9fda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
