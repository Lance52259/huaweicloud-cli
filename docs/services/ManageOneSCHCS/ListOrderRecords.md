# ListOrderRecords

查询订单的操作记录。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX/records
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.0/orders/{{order_id}}/records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --order_id
    required    string    path    订单id，最大长度36。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListOrderRecords --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "action": "submit",
    "comments": "this is a comments",
    "en_message": "submit order success",
    "error_code": "2323232329",
    "handle_time": "ecs",
    "handle_user_id": "3fcbc73ace9240f1bb3888b688d84763",
    "handle_user_name": "ecs001",
    "id": "5fcbc73ace9240f1bb3888b688d84763",
    "order_id": "7fcbc73ace9240f1bb3888b688d84763",
    "result": "success",
    "zh_message": "TiJaoDingDanChengGong"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
