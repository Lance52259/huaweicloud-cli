# ListOrderAttachments

查询订单附件列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.0/orders/{{order_id}}/attachments`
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
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListOrderAttachments --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "attachment_id": "5fcbc73ace9240f1bb3888b688d84763",
    "attachment_name": "3fcbc73ace9240f1bb3888b688d84763",
    "attachment_size": 100000,
    "attachment_type": "ecs",
    "create_time": "1525555555",
    "delete_flag": 0
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
