# CreateSubscriptionsReq

订购接口，原HCS的订购（HCS服务使用，线上服务不建议使用）
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"subscriptions": [{"order_type": "presave","operate_type": "apply","product_id": "bb22d9dde7304c529568826e48f5ff28","project_id": "d559a3fc329443efbee79b555d9b332a","region_id": "cn-global-171","cloud_infra_id": "global-171","service_type": "vpc","comments": "","tenancy": 0,"time_zone": "GMT+08:00","secret_params": "","params": "{\"regionId\":\"cn-global-171\",\"tenant_id\":\"d559a3fc329443efbee79b555d9b332a\",\"vpc\":{\"name\":\"vpc-97ad\",\"external_gateway_info\":{\"network_id\":\"e5f71c03-171c-438f-9b75-a76dd9c51a83\"}},\"subnet\":{\"regionId\":\"cn-global-171\",\"tenantId\":\"d559a3fc329443efbee79b555d9b332a\",\"availableZoneId\":\"\",\"name\":\"subnet-97ae\",\"dhcpEnable\":true,\"cidr\":\"accessip/24\",\"gatewayIp\":\"accessip\",\"dnsList\":[\"accessip\",\"accessip\"]},\"display\":{\"en_US\":[{\"label\":\"Region\",\"value\":\"华北(orderp1)\",\"type\":\"string\"},{\"label\":\"VPC Name\",\"value\":\"vpc-97ad\",\"type\":\"string\"},{\"label\":\"External Network\",\"value\":\"dummy_external_network\",\"type\":\"string\"}],\"zh_CN\":[{\"label\":\"区域\",\"value\":\"华北(orderp1)\",\"type\":\"string\"},{\"label\":\"VPC名称\",\"value\":\"vpc-97ad\",\"type\":\"string\"},{\"label\":\"外部网络\",\"value\":\"dummy_external_network\",\"type\":\"string\"}]}}","old_subscription_id": "bb22d9dde7304c5295688adsadfp9f18","force_delay": false,"partial_delay": false,"rate_params": "","contract_number": "7304c5295688a","is_update_tenancy": true}]}' https://accessip:port/rest/subscription/v3.0/subscriptions
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/subscription/v3.0/subscriptions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --subscriptions.[N].operate_type
    required    string    body    订单类型，取值范围为：apply:申请、clone:克隆、modify:修改、delete:删除、delay:延期、softdelete:加入回收站(软删除)、 restore:从回收站中恢复、snapshot:快照，与服务操作定义类型，最大长度64。
  --subscriptions.[N].region_id
    required    string    body    Region ID,最大长度36。
  --subscriptions.[N].service_type
    required    string    body    服务类型,最大长度32。
  --subscriptions.[N].attachment_key
    optional    string    body    关联附件随机码,最大长度36
  --subscriptions.[N].cloudServiceForm
    optional    string    body    订单请求数据。最大长度66000
  --subscriptions.[N].cloud_infra_id
    optional    string    body    资源池ID，最大长度64。
  --subscriptions.[N].comments
    optional    string    body    备注,最大长度1024。
  --subscriptions.[N].contract_number
    optional    string    body    订单关联的合同号。最大长度50
  --subscriptions.[N].delay_implement_time
    optional    integer    body    订单延时执行时间时间戳。
  --subscriptions.[N].force_delay
    optional    boolean    body    对订单关联的资源进行延期，是否对资源强制延期到统一有效期, 是：true，否：false。
  --subscriptions.[N].is_update_tenancy
    optional    boolean    body    是否允许修改到期时间。是：true，不是：false
  --subscriptions.[N].old_subscription_id
    optional    string    body    原订单id,最大长度36。
  --subscriptions.[N].order_ext_params
    optional    string    body    扩展参数。最大长度5120。
  --subscriptions.[N].order_type
    optional    string    body    是否加入购物车，取值范围为:presave:加入购物车。
  --subscriptions.[N].params
    optional    string    body    参数，云服务的界面输入参数信息放到这个字段里面。不能包含敏感信息。最大长度3M。
    json结构，要求：
    1、申请操作，count属性必选，存放申请的实例数量
    2、所有操作中display属性必须存在，ManageOne会取其中的内容，作为订单详情、操作日志详情呈现给用户。示例：
    "display": {
    	"en_US": [{
    		"type": "string",
    		"value": "Shenzhen Guangdong",
    		"label": "province"
    	}，{
    		"label": "region",
    		"type": "string",
    		"value": "shenzhen-region-1"
    	}],
    	"zh_CN": [{
    		"type": "string",
    		"value": "广东省深圳市",
    		"label": "省份"
    	}]
    }
    其中label为呈现给用户的参数名称；type为参数值的类型，暂时固定传string；value为参数具体值。需要以操作当时的语言环境做国际化。
    如果是变更操作，变更前的参数放在oldDisplay参数中,结构和要求和display一致；变更后的参数放在display参数中。
    3、非申请类订单，需要携带
    {
      ids:[{
          "id": "资源id",
          "tenancy": "有效期可选,（延期类订单必选,有效期是具体时间，请按照当前时区计算为yyyy-MM-dd 23:59:59 并转为UTC时间下发）",
          "service_type": "服务类型，如果某资源的服务类型和外层的service_type不一致的话，需要单独制定服务类型",
          "name": "资源实例的名称"
      }]
    }
  --subscriptions.[N].partial_delay
    optional    boolean    body    对订单关联的资源进行延期，是否延期部分资源（延期后有效期大于当前有效期的资源）, 是：true，否：false。
  --subscriptions.[N].pre_order_id
    optional    string    body    前置的订单id,最大长度36。
  --subscriptions.[N].product_id
    optional    string    body    产品id,订单类型为：apply必须传，最大长度36。
  --subscriptions.[N].project_id
    optional    string    body    资源空间ID,订单类型为：apply必须传，最大长度36。
  --subscriptions.[N].quotas
    optional    string    body    Servicebroker配额信息。Json格式：[{"projectId":"projectId","regionId":"regionId",
    "usages":[{"resources":[{"resource":"firewall","used":1.0}],"serviceId":"vpc"}],"userId":"userId"}]，最大长度4096。（已废弃）
  --subscriptions.[N].rate_params
    optional    string    body    预计费参数。josn格式："[{'price': '单价','params': [查询单价时的参数],'unit': {'zh_CN': '中文单位','en_US': '英文单位'}}]"，最大长度500000
  --subscriptions.[N].reason
    optional    string    body    申请理由,最大长度1024。
  --subscriptions.[N].secret_params
    optional    string    body    敏感参数,例如：密码等，参数结构云服务感知。最大长度3M。
  --subscriptions.[N].tenancy
    optional    string    body    到期时间,0表示无限期,申请类的订单也可以传一个天数，用于后台计算当前系统时间,type为“apply”或者“delay”时有效。
  --subscriptions.[N].time_zone
    optional    string    body    时区。例如：Asia/Shanghai。
  --subscriptions.[N].timeout_interval
    optional    integer    body    订单超时时间。值域：-1到1000，单位小时
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateSubscriptionsReq --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateSubscriptionsReq --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subscriptions": [
      {
        "attachment_key": "value",
        "cloudServiceForm": "value",
        "cloud_infra_id": "value",
        "comments": "value",
        "contract_number": "value",
        "delay_implement_time": 1,
        "force_delay": true,
        "is_update_tenancy": true,
        "old_subscription_id": "value",
        "operate_type": "value",
        "order_ext_params": "value",
        "order_type": "value",
        "params": "value",
        "partial_delay": true,
        "pre_order_id": "value",
        "product_id": "value",
        "project_id": "value",
        "quotas": "value",
        "rate_params": "value",
        "reason": "value",
        "region_id": "value",
        "secret_params": "value",
        "service_type": "value",
        "tenancy": "value",
        "time_zone": "value",
        "timeout_interval": 1
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS CreateSubscriptionsReq --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": null,
  "expected_total": "1",
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
