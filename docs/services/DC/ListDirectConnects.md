# ListDirectConnects

查询租户创建的所有的direct connect对象.

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/direct-connects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤资源实例
  --fields
    optional    array    query    显示字段列表
  --hosting_id
    optional    array    query    根椐运营专线ID过滤托管专线列表
  --id
    optional    array    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --name
    optional    array    query    根据名字过滤查询，可查询多个名字。
  --sort_dir
    optional    array    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListDirectConnects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListDirectConnects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "hosting_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ListDirectConnects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    操作请求ID
  direct_connects.[N].id
    string    物理专线标识符ID
  direct_connects.[N].tenant_id
    string    实例所属项目ID。
  direct_connects.[N].name
    string    物理专线名字
  direct_connects.[N].description
    string    物理专线描述信息
  direct_connects.[N].port_type
    string    物理专线接入接口的类型，支持1G 10G 40G 100G
  direct_connects.[N].bandwidth
    integer    物理专线接入带宽，单位Mbps。
  direct_connects.[N].location
    string    专线的接入位置信息
  direct_connects.[N].peer_location
    string    物理专线对端所在的物理位置，省/市/街道或IDC名字。
  direct_connects.[N].device_id
    string    物理专线连接的设备的标识ID
  direct_connects.[N].type
    string    物理专线的类型，类型包括标准(standard)，运营专线(hosting)，托管专线（hosted）[，一站式标准（onestop_standard），一站式托管（onestop_hosted）](tag:hws)。
  direct_connects.[N].hosting_id
    string    hosted物理专线对应的hosting物理专线的ID
  direct_connects.[N].charge_mode
    string    计费模式：prepayment/bandwidth/traffic
  direct_connects.[N].provider
    string    物理专线连接的线路运营商
    [如：中国电信 中国联通 中国移动 中国其他 境外其他专线归属的运营商](tag:hws,hws_hk)
  direct_connects.[N].admin_state_up
    boolean    管理状态：true或false
  direct_connects.[N].vlan
    integer    为托管hosted物理专线分配的vlan。
  direct_connects.[N].status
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
  direct_connects.[N].apply_time
    string    物理专线的申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connects.[N].create_time
    string    物理专线的创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connects.[N].provider_status
    string    物理专线的运营商操作状态，合法值是：ACTIVE， DOWN
  direct_connects.[N].peer_port_type
    string    连接对端的端口类型
  direct_connects.[N].peer_provider
    string    专线连接对接的运营商
  direct_connects.[N].order_id
    string    物理专线对应订单号，用于支持包周期计费，识别用户订单
  direct_connects.[N].product_id
    string    物理专线订单对应产品标识，用于订制包周期套餐等计费策略
  direct_connects.[N].spec_code
    string    物理专线订单对应产品规格，用于订制包周期套餐等计费策略
  direct_connects.[N].period_type
    integer    物理专线对应订单号对应包周期的类型
  direct_connects.[N].period_num
    integer    物理专线对应的包周期时间
  direct_connects.[N].vgw_type
    string    专线要求的网关类型
  direct_connects.[N].lag_id
    string    物理专线归属的链路聚合组（lag）的ID
  direct_connects.[N].signed_agreement_status
    string    专线协议的签署状态
  direct_connects.[N].signed_agreement_time
    string    专线协议的签署时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  direct_connects.[N].enterprise_project_id
    string    实例所属企业项目ID
  direct_connects.[N].tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  direct_connects.[N].tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  direct_connects.[N].locales.en_us
    string    区域英文名称。
  direct_connects.[N].locales.zh_cn
    string    区域中文名称。
  direct_connects.[N].support_feature.[N]
    array<string>    用户专线可支持的特性列表[（功能暂不支持）](tag:dt)
  direct_connects.[N].ies_id
    string    归属的CloudPond站点的ID[（功能暂不支持）](tag:dt)
  direct_connects.[N].reason
    string    如果专线资源的状态是Error的情况下，该参数会显示相关错误信息。[（功能暂不支持）](tag:dt)
  direct_connects.[N].email
    string    客户邮箱信息[（功能暂不支持）](tag:dt)
  direct_connects.[N].onestop_product_id
    string    该参数用于销售线路场景，标识一站式专线产品ID[（功能暂不支持）](tag:dt)
  direct_connects.[N].building_line_product_id
    string    该参数用于销售线路场景，标识机房内部线路资源产品ID[（功能暂不支持）](tag:dt)
  direct_connects.[N].last_onestop_product_id
    string    该参数用于销售线路场景，标识变更前的一站式专线产品ID，用于在做线路带宽变更时保存上一次的记录。[（功能暂不支持）](tag:dt)
  direct_connects.[N].last_building_line_product_id
    string    该参数用于销售线路场景，标识变更前机房内部线路资源产品ID，用于在做线路带宽变更时保存上一次的记录。[（功能暂不支持）](tag:dt)
  direct_connects.[N].modified_bandwidth
    integer    线路带宽变更后的带宽值[（功能暂不支持）](tag:dt)
  direct_connects.[N].change_mode
    integer    标识续费变更的一种状态[（功能暂不支持）](tag:dt)
  direct_connects.[N].onestopdc_status
    string    一站式专线状态[（功能暂不支持）](tag:dt)
  direct_connects.[N].public_border_group
    string    归属的可用区对应的边界组(public border group)，标识是否homezone局点。[（功能暂不支持）](tag:dt)
  direct_connects.[N].auto_renew
    integer    用于标识包周期产品是否自动续订[（功能暂不支持）](tag:dt)
  direct_connects.[N].ratio_95peak
    integer    95计费保底带宽率[（功能暂不支持）](tag:dt)
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "direct_connects": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "183717507e98ad335d5d93bac47f66a1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
