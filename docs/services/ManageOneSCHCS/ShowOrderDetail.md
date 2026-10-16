# ShowOrderDetail

查询订单详情。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.0/orders/{{order_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --order_id
    required    string    path    订单id,最大长度36。
  --sensitive_type
    optional    string    query    敏感信息类型，取值phone或email。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowOrderDetail --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_infra_id": "tgthj73ace9240f1bb3888b688d8jk76",
  "comments": "this is a desc for the order",
  "complete_time": "12312312313131313",
  "contract_number": "xxx",
  "create_time": "122312312312313",
  "email": "xxx",
  "implement_time": "12312312312312",
  "order_id": "5fcbc73ace9240f1bb3888b688d84763",
  "params": "{CPU:4, memory:8}",
  "phone": "xxx",
  "product_defination_params": "{az:global-01, dc:dc-01}",
  "product_id": "4n23c73ace9240f1bb3888b688d8ww09",
  "service_type": "ecs",
  "status": "executing",
  "tenancy": "2017-12-12 12:00:03",
  "type": "apply",
  "user_id": "2wqbc73ace9240f1bb3888b688d84ab3",
  "user_name": "admin",
  "vdc_id": "1123c73ace9240f1bb3888b688d8wwe2"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
