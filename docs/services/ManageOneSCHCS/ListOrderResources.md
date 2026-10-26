# ListOrderResources

查询订单中的资源列表。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX/resources
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.0/orders/{{order_id}}/resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --order_id
    required    string    path    订单id，最大长度36。
  --limit
    required    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：50。
  --start
    required    string    query    分页查询，起始值，0~1000000，默认值：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListOrderResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListOrderResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "order_id": "value"
  },
  "query": {
    "limit": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListOrderResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "action": "delete",
    "az_id": "2wqbc73ace9240f1bb3888b688d84ab3",
    "cloud_infra_id": "65cbc73ace9240f1bb3888b688dgh768",
    "en_message": "delete resources success",
    "error_code": "12312312312312",
    "id": "5fcbc73ace9240f1bb3888b688d84763",
    "order_id": "7fcbc73ace9240f1bb3888b688d84763",
    "project_id": "4wqbc73ace9240f1bb3888b688d84ab3",
    "record_time": "2017-10-29 10:11:52",
    "region_id": "0fcbc73ace9240f1bb3888b688d84763",
    "resource_id": "3fcbc73ace9240f1bb3888b688d84763",
    "resource_name": "ecs001",
    "resource_type": "ecs",
    "result": "success",
    "zh_message": "ShanChuZiYuanChengGong"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
