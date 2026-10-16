# ShowFlavor

查询规格的详情。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/flavors/{{flavor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_id
    required    string    path    **参数解释**：规格ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowFlavor/v3 --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  flavor.id
    string    **参数解释**：规格ID。
    
    **取值范围**：不涉及
  flavor.info.connection
    integer    **参数解释**：最大并发连接数。单位：个。
    
    **取值范围**：不涉及
  flavor.info.cps
    integer    **参数解释**：每秒新建连接数。单位：个。
    
    **取值范围**：不涉及
  flavor.info.tls_connection
    integer    **参数解释**：tls最大并发连接数。单位：个。
    
    **取值范围**：不涉及
  flavor.info.tls_cps
    integer    **参数解释**：tls每秒新建连接数。单位：个。
    
    **取值范围**：不涉及
  flavor.info.qps
    integer    **参数解释**：每秒查询速率。单位：个。仅7层LB有该指标。
    
    **取值范围**：不涉及
  flavor.info.bandwidth
    integer    **参数解释**：带宽。单位：Kbit/s。
    
    **取值范围**：不涉及
  flavor.info.lcu
    integer    **参数解释**：当前flavor对应的lcu数量。单位：个。
    
    **取值范围**：不涉及
    
    > LCU是用来衡量独享型ELB处理性能综合指标，LCU值越大，性能越好。
  flavor.info.https_cps
    integer    **参数解释**：https新建连接数，仅7层LB有该指标。单位：个。
    
    **取值范围**：不涉及
  flavor.name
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
  flavor.shared
    boolean    **参数解释**：是否公共规格。
    
    **取值范围**：
    - true表示公共规格，所有租户可见。
    - false表示私有规格，为当前租户所有。
  flavor.project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  flavor.type
    string    **参数解释**：规格类别。
    
    **取值范围**：
      - L4和L7 表示四层网络型和七层应用型flavor。
      - gwlb 表示网关型LB的flavor。
      - L4_elastic和L7_elastic 表示弹性扩缩容实例的下限规格。已废弃，请勿使用。
      - L4_elastic_max、L7_elastic_max和gwlb_elastic_max表示弹性扩缩容实例的上限规格。
  flavor.flavor_sold_out
    boolean    **参数解释**：[是否售罄。](tag:hws)[是否无法购买该规格的LB。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **取值范围**：
    - true：[已售罄，将](tag:hws)无法购买该规格的LB。
    - false：[未售罄，](tag:hws)可购买该规格的LB。
  flavor.public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
  flavor.category
    integer    **参数解释**：可用区子类型编码。该字段主要用于区分在边缘场景下，边缘AZ的类型。
    
    **取值范围**：0表示center，21表示homezone，41表示IES。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor": {
    "category": 0,
    "flavor_sold_out": false,
    "id": "3588b525-63ed-4b8f-8a03-6aaa9ad1c36a",
    "info": {
      "bandwidth": 10000000,
      "connection": 8000000,
      "cps": 80000,
      "lcu": 100,
      "qps": 160000
    },
    "name": "L7_flavor.elb.s2.large",
    "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
    "public_border_group": "center",
    "shared": true,
    "type": "L7"
  },
  "request_id": "3b9fb516-b7bb-4760-9128-4a23dd36ae10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
