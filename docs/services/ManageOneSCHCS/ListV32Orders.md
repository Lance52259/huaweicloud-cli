# ListV32Orders

查询订单列表，该接口不返回订单的参数，如果需要获取订单参数，则通过接口（/rest/order/v3.2/parameters/{order_id}/params）获取。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.2/orders?start=0&limit=10
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.2/orders`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --limit
    required    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --start
    required    string    query    分页查询，起始值，0~1000000，默认值：0。
  --create_user_id
    optional    string    query    订单创建者id,最大长度36。
  --create_user_name
    optional    string    query    订单创建者名称，最大长度256。
  --domain_id
    optional    string    query    租户ID，最大长度64。
  --end_time
    optional    string    query    查询结束时间，时间格式：2017-12-12 12:00:00。
  --extend_params
    optional    string    query    查询条件参数，json格式，最大长度512，包含的键值为：resource_name、resource_id，例如：{"resource_name":xxx,"resource_id":"xxx"}。
  --order_id
    optional    string    query    订单id，最大长度36。
  --order_type
    optional    string    query    订单类型，取值范围为：apply:申请、modify:变更、delete:删除、delay:延期、softdelete:加入回收站、restore:从回收站还原、subscribe:订阅、unsubscribe:退订，最大长度64。type、order_type参数只能有一个。
  --product_name
    optional    string    query    服务名称，最大长度64。
  --service_type
    optional    string    query    订单对应的服务类型，最大长度32。
  --service_type_value
    optional    string    query    服务类型名称，最大长度64。
  --sort_dir
    optional    string    query    排序方式升序降序 asc或者desc。
  --sort_key
    optional    string    query    排序关键字,取值：create_time,tenancy。
  --start_time
    optional    string    query    查询开始时间，时间格式：2017-12-12 12:00:00。
  --status
    optional    string    query    订单状态：handling：处理中,approving：审批中,processing：实施中,reSubmitting：待修改提交,partialSuccessed：部分成功,failed：失败,successed：成功,closed：关闭,timeout：超时,reProcessing：待提交实施,pending：待提交审批,unfinished：未完成,finished：完成。
  --type
    optional    string    query    订单类型，取值范围为：apply:申请、clone:克隆、modify:修改、delete:删除、delay:延期、softdelete:加入回收站(软删除)、restore:从回收站中恢复、snapshot:快照，与服务操作定义类型，最大长度64。
  --vdc_id
    optional    string    query    当前操作的vdcid，最大长度36。
  --vdc_value
    optional    string    query    vdc名称，最大长度64。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListV32Orders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListV32Orders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "create_user_id": "value",
    "create_user_name": "value",
    "domain_id": "value",
    "end_time": "value",
    "extend_params": "value",
    "limit": "value",
    "order_id": "value",
    "order_type": "value",
    "product_name": "value",
    "service_type": "value",
    "service_type_value": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "status": "value",
    "type": "value",
    "vdc_id": "value",
    "vdc_value": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListV32Orders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orders": [
    {
      "cloud_infra_id": "56jkc73ace9240f1bb3888b688d8fgnh",
      "comments": "this is a desc for the order",
      "complete_time": "12312312313131313",
      "contract_number": "ecs",
      "create_time": "122312312312313",
      "implement_time": "12312312312312",
      "order_id": "5fcbc73ace9240f1bb3888b688d84763",
      "params": "{CPU:4, memory:8}",
      "product_defination_params": "{az:global-01, dc:dc-01}",
      "product_id": "4n23c73ace9240f1bb3888b688d8ww09",
      "service_type": "ecs",
      "status": "executing",
      "tenancy": "3600",
      "type": "apply",
      "user_id": "2wqbc73ace9240f1bb3888b688d84ab3",
      "user_name": "admin",
      "vdc_id": "1123c73ace9240f1bb3888b688d8wwe2"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
