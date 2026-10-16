# CreateSubscriptions

订购接口，线上服务建议使用该接口。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"cloud_services":[{"cloud_service_endpoint":"https://accessip:port/hss/v1/864fb898f543476eb6236d704d33b04e/hss/mo_open_resource","cloud_service_form":"{\"cloudServiceType\":\"hws.service.type.hss\",\"productId\":\"841730d5fa8b42759f931ba3e1df01f8\",\"regionId\":\"sa-fb-1\",\"resourceSpecCode\":\"hss.version.enterprise\",\"resourceType\":\"hws.resource.type.hss\",\"subscriptionNum\":1}","cloud_service_id":"hss","cloud_service_method":"POST","operate_type":"apply","product_id":"841730d5fa8b42759f931ba3e1df01f8","product_spec_desc":"{\"display\":{\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"sa-fb-1\"},{\"label\":\"Version\",\"type\":\"string\",\"value\":\"Enterprise\"}],\"zh_CN\":[{\"label\":\"区域\",\"type\":\"string\",\"value\":\"东南(hss)\"},{\"label\":\"版本\",\"type\":\"string\",\"value\":\"企业版\"}]}}","region_id":"sa-fb-1","subscription_num":1}],"tenant_id":"864fb898f543476eb6236d704d33b04e"}' https://accessip:port/rest/subscription/v3.1/subscriptions
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/subscription/v3.1/subscriptions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --cloud_services.[N].cloud_service_endpoint
    required    string    body    回调云服务的URL，最大长度1024。
  --cloud_services.[N].cloud_service_form
    required    string    body    回调云服务的参数，最大长度4096。
  --cloud_services.[N].cloud_service_id
    required    string    body    服务ID，最大长度64。
  --cloud_services.[N].operate_type
    required    string    body    订单类型，取值范围为：apply:申请、clone:克隆、modify:修改、delete:删除、delay:延期、softdelete:加入回收站(软删除)、 restore:从回收站中恢复、snapshot:快照，与服务操作定义类型，最大长度64。
  --cloud_services.[N].product_spec_desc
    required    string    body    参数，云服务的界面输入参数信息放到这个字段里面。不能包含敏感信息。最大长度10000。
    json结构，要求：
    1、所有操作中display属性必须存在，ManageOne会取其中的内容，作为订单详情、操作日志详情呈现给用户。示例：
    {"display": {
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
    }}
    其中label为呈现给用户的参数名称；type为参数值的类型，暂时固定传string；value为参数具体值。需要以操作当时的语言环境做国际化。
    如果是变更操作，变更前的参数放在oldDisplay参数中,结构和要求和display一致；变更后的参数放在display参数中。
  --cloud_services.[N].region_id
    required    string    body    区域ID, 最大长度64。
  --cloud_services.[N].subscription_num
    required    integer    body    订购数量，取值0-1000。
  --cloud_services.[N].attachment_key
    optional    string    body    关联附件随机码,最大长度36
  --cloud_services.[N].available_zone_id
    optional    string    body    可用分区，最大长度64。
  --cloud_services.[N].cloud_federated_id
    optional    string    body    云联邦id,最大长度64。
  --cloud_services.[N].cloud_service_method
    optional    string    body    回调云服务的URL 类型，最大长度8，POST、PUT、DELETE，默认值是POST。
  --cloud_services.[N].cloud_service_type
    optional    string    body    用户购买的云服务的主云服务类型，最大长度64。
  --cloud_services.[N].comments
    optional    string    body    备注, 最大长度1024。
  --cloud_services.[N].contract_number
    optional    string    body    订单关联的合同号。最大长度50
  --cloud_services.[N].delay_implement_time
    optional    integer    body    订单延时执行时间时间戳。指定时间毫秒数
  --cloud_services.[N].enterprise_project_id
    optional    string    body    企业项目Id，最大长度64。
  --cloud_services.[N].hw_subscription_id
    optional    string    body    华为云订单id,最大长度36。
  --cloud_services.[N].is_update_tenancy
    optional    boolean    body    是否允许修改到期时间。是：true，不是：false
  --cloud_services.[N].old_subscription_id
    optional    string    body    原订单id, 最大长度36。
  --cloud_services.[N].product_id
    optional    string    body    服务id,订单类型为：apply必须传，最大长度36。
  --cloud_services.[N].quotas
    optional    string    body    Servicebroker配额信息。Json格式：[{"projectId":"projectId","regionId":"regionId",
    "usages":[{"resources":[{"resource":"firewall","used":1.0}],"serviceId":"vpc"}],"userId":"userId"}]，最大长度4096。（已废弃）
  --cloud_services.[N].rate_params
    optional    string    body    预计费参数。josn格式："[{'price': '单价','params': [查询单价时的参数],'unit': {'zh_CN': '中文单位','en_US': '英文计价单位'}}]"，最大长度500000。
  --cloud_services.[N].reason
    optional    string    body    申请理由,最大长度1024。
  --cloud_services.[N].resource_info
    optional    string    body    非申请类订单，需要携带，最大长度20000
       { ids:[
        {
        'id': ,  资源id
        'tenancy': 有效期可选,（延期类订单必选,有效期是具体时间，请按照当前时区计算为yyyy-MM-dd 23:59:59 并转为UTC时间下发）
        'service_type':服务类型，如果某资源的服务类型和外层的service_type不一致的话，需要单独制定服务类型
        ‘name’: 资源实例的名称
    }]}
  --cloud_services.[N].tenancy
    optional    string    body    到期时间,0表示无限期,申请类的订单也可以传一个天数，用于后台计算当前系统时间,type为“apply”或者“delay”时有效。
  --cloud_services.[N].time_zone
    optional    string    body    时区。例如：Asia/Shanghai。
  --cloud_services.[N].timeout_interval
    optional    integer    body    订单超时时间。值域：-1到1000，单位小时
  --tenant_id
    optional    string    body    资源空间 ID，最大长度36。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_services": [
      {
        "attachment_key": "value",
        "available_zone_id": "value",
        "cloud_federated_id": "value",
        "cloud_service_endpoint": "value",
        "cloud_service_form": "value",
        "cloud_service_id": "value",
        "cloud_service_method": "value",
        "cloud_service_type": "value",
        "comments": "value",
        "contract_number": "value",
        "delay_implement_time": 1,
        "enterprise_project_id": "value",
        "hw_subscription_id": "value",
        "is_update_tenancy": true,
        "old_subscription_id": "value",
        "operate_type": "value",
        "product_id": "value",
        "product_spec_desc": "value",
        "quotas": "value",
        "rate_params": "value",
        "reason": "value",
        "region_id": "value",
        "resource_info": "value",
        "subscription_num": 1,
        "tenancy": "value",
        "time_zone": "value",
        "timeout_interval": 1
      }
    ],
    "tenant_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
