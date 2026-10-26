# CommitSubscriptions

购物车提交订购接口。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/shoppingcart/v3.0/subscriptions
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/shoppingcart/v3.0/subscriptions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --operate_type
    required    string    body    订单类型，取值范围为：apply:申请。
  --project_id
    required    string    body    资源空间ID,最大长度36。
  --region_id
    required    string    body    Region ID,最大长度36。
  --subscriptions.[N].id
    required    string    body    购物车中项目的id。最大长度36
  --attachment_key
    optional    string    body    关联附件随机码,最大长度36
  --comments
    optional    string    body    备注,最大长度1024。
  --contract_number
    optional    string    body    订单关联的合同号。最大长度50。
  --order_ext_params
    optional    string    body    扩展参数。最大长度5120。
  --subscriptions.[N].rate_params
    optional    string    body    提交订购时的计费参数(参数已废弃)。json格式"[{'price': 'price','params': [查询单价时的参数],'unit': {'zh_CN': '中文单位','en_US': '英文单位'}}]"，最大长度500000
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CommitSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CommitSubscriptions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachment_key": "value",
    "comments": "value",
    "contract_number": "value",
    "operate_type": "value",
    "order_ext_params": "value",
    "project_id": "value",
    "region_id": "value",
    "subscriptions": [
      {
        "id": "value",
        "rate_params": "value"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CommitSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": "123",
  "expected_total": 1,
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
