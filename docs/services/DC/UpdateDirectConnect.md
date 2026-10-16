# UpdateDirectConnect

更新物理连接信息，包括名字,描述等信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/direct-connects/{{direct_connect_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --direct_connect_id
    required    string    path    物理专线连接ID。
  --direct_connect.bandwidth
    optional    integer    body    指定托管专线接入带宽,单位Mbps。[注：标准或运营专线的带宽不能降低！](tag:dt)
  --direct_connect.description
    optional    string    body    物理专线的描述信息
  --direct_connect.name
    optional    string    body    物理专线的名字
  --direct_connect.peer_location
    optional    string    body    物理专线对端所在的物理位置，省/市/街道或IDC名字
  --direct_connect.provider_status
    optional    string    body    更新运营商状态，合法值是：ACTIVE,DOWN
  --direct_connect.status
    optional    string    body    更新资源状态，合法值是：PENDING_PAY,APPLY
```

## 请求示例

1. 执行 `hcloud DC UpdateDirectConnect --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateDirectConnect --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "direct_connect": {
      "bandwidth": 1,
      "description": "value",
      "name": "value",
      "peer_location": "value",
      "provider_status": "value",
      "status": "value"
    }
  },
  "path": {
    "direct_connect_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC UpdateDirectConnect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  direct_connect
    string    -
  direct_connect.admin_state_up
    boolean    管理状态：true或false
  direct_connect.apply_time
    string    物理专线的申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connect.auto_renew
    integer    用于标识包周期产品是否自动续订[（功能暂不支持）](tag:dt)
  direct_connect.bandwidth
    integer    物理专线接入带宽，单位Mbps。
  direct_connect.building_line_product_id
    string    该参数用于销售线路场景，标识机房内部线路资源产品ID[（功能暂不支持）](tag:dt)
  direct_connect.change_mode
    integer    标识续费变更的一种状态[（功能暂不支持）](tag:dt)
  direct_connect.charge_mode
    string    计费模式：prepayment/bandwidth/traffic
  direct_connect.create_time
    string    物理专线的创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connect.description
    string    物理专线描述信息
  direct_connect.device_id
    string    物理专线连接的设备的标识ID
  direct_connect.email
    string    客户邮箱信息[（功能暂不支持）](tag:dt)
  direct_connect.enterprise_project_id
    string    实例所属企业项目ID
  direct_connect.hosting_id
    string    hosted物理专线对应的hosting物理专线的ID
  direct_connect.id
    string    物理专线标识符ID
  direct_connect.ies_id
    string    归属的CloudPond站点的ID[（功能暂不支持）](tag:dt)
  direct_connect.lag_id
    string    物理专线归属的链路聚合组（lag）的ID
  direct_connect.last_building_line_product_id
    string    该参数用于销售线路场景，标识变更前机房内部线路资源产品ID，用于在做线路带宽变更时保存上一次的记录。[（功能暂不支持）](tag:dt)
  direct_connect.last_onestop_product_id
    string    该参数用于销售线路场景，标识变更前的一站式专线产品ID，用于在做线路带宽变更时保存上一次的记录。[（功能暂不支持）](tag:dt)
  direct_connect.locales
    string    -
  direct_connect.locales.en_us
    string    区域英文名称。
  direct_connect.locales.zh_cn
    string    区域中文名称。
  direct_connect.location
    string    专线的接入位置信息
  direct_connect.modified_bandwidth
    integer    线路带宽变更后的带宽值[（功能暂不支持）](tag:dt)
  direct_connect.name
    string    物理专线名字
  direct_connect.onestop_product_id
    string    该参数用于销售线路场景，标识一站式专线产品ID[（功能暂不支持）](tag:dt)
  direct_connect.onestopdc_status
    string    一站式专线状态[（功能暂不支持）](tag:dt)
  direct_connect.order_id
    string    物理专线对应订单号，用于支持包周期计费，识别用户订单
  direct_connect.peer_location
    string    物理专线对端所在的物理位置，省/市/街道或IDC名字。
  direct_connect.peer_port_type
    string    连接对端的端口类型
  direct_connect.peer_provider
    string    专线连接对接的运营商
  direct_connect.period_num
    integer    物理专线对应的包周期时间
  direct_connect.period_type
    integer    物理专线对应订单号对应包周期的类型
  direct_connect.port_type
    string    物理专线接入接口的类型，支持1G 10G 40G 100G
  direct_connect.product_id
    string    物理专线订单对应产品标识，用于订制包周期套餐等计费策略
  direct_connect.provider
    string    物理专线连接的线路运营商
    [如：中国电信 中国联通 中国移动 中国其他 境外其他专线归属的运营商](tag:hws,hws_hk)
  direct_connect.provider_status
    string    物理专线的运营商操作状态，合法值是：ACTIVE， DOWN
  direct_connect.public_border_group
    string    归属的可用区对应的边界组(public border group)，标识是否homezone局点。[（功能暂不支持）](tag:dt)
  direct_connect.ratio_95peak
    integer    95计费保底带宽率[（功能暂不支持）](tag:dt)
  direct_connect.reason
    string    如果专线资源的状态是Error的情况下，该参数会显示相关错误信息。[（功能暂不支持）](tag:dt)
  direct_connect.signed_agreement_status
    string    专线协议的签署状态
  direct_connect.signed_agreement_time
    string    专线协议的签署时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connect.spec_code
    string    物理专线订单对应产品规格，用于订制包周期套餐等计费策略
  direct_connect.status
    string    资源状态，合法值是：
    ACTIVE：专线已经开通完成且线路处于正常状态
    DOWN：专线对应的端口处于down的状态，可能存在线路故障等异常。
    BUILD：申请专线正在施工建设中
    ERROR：专线配置异常，请联系客服解决相关问题。
    PENDING_DELETE：正在删除
    DELETED：已删除
    APPLY：申请开通
    DENY：客户需求无法满足，拒绝工勘。
    PENDING_PAY：待支付
    PAID：已支付
    PENDING_SURVEY：待工勘
    LEASED_LINE_DELIVERY：运营商施工
  direct_connect.support_feature
    array    用户专线可支持的特性列表[（功能暂不支持）](tag:dt)
  direct_connect.tags
    array    标签信息
  direct_connect.tags.key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  direct_connect.tags.value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  direct_connect.tenant_id
    string    -
  direct_connect.type
    string    物理专线的类型，类型包括标准(standard)，运营专线(hosting)，托管专线（hosted）[，一站式标准（onestop_standard），一站式托管（onestop_hosted）](tag:hws)。
  direct_connect.vgw_type
    string    专线要求的网关类型
  direct_connect.vlan
    integer    为托管hosted物理专线分配的vlan。
  request_id
    string    操作请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "direct_connect": {
    "admin_state_up": true,
    "apply_time": "2022-04-22T06:36:06.000Z",
    "auto_renew": 0,
    "bandwidth": 1000,
    "building_line_product_id": "string",
    "change_mode": 0,
    "charge_mode": "bandwidth",
    "create_time": "2022-04-22T06:36:06.000Z",
    "description": "direct to ExampleLocation",
    "device_id": "10.200.1.20",
    "email": "cloud@example.com",
    "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "hosting_id": "41a30e95-3589-4cf9-b489-270b95ad64b3",
    "id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
    "ies_id": "string",
    "lag_id": "string",
    "last_building_line_product_id": "string",
    "last_onestop_product_id": "string",
    "locales": {
      "en_us": "hangzhou-Odin",
      "zh_cn": "杭州奥丁"
    },
    "location": "BJ-ZJ",
    "modified_bandwidth": 0,
    "name": "client-dc-80bd",
    "onestop_product_id": "string",
    "onestopdc_status": "string",
    "order_id": "string",
    "peer_location": "北京海淀区北太平庄",
    "peer_port_type": "string",
    "peer_provider": "string",
    "period_num": 0,
    "period_type": 0,
    "port_type": "10G",
    "product_id": "string",
    "provider": "china telecom",
    "provider_status": "ACTIVE",
    "public_border_group": "string",
    "ratio_95peak": 0,
    "reason": "string",
    "signed_agreement_status": "signed",
    "signed_agreement_time": "2022-04-22T06:36:06.000Z",
    "spec_code": "string",
    "status": "BUILD",
    "support_feature": [
      "string"
    ],
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "32f7402e18154ce5861c9989df956394",
    "type": "hosted",
    "vgw_type": "default",
    "vlan": 0
  },
  "request_id": "183717507e98ad335d5d93bac47f66a1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
