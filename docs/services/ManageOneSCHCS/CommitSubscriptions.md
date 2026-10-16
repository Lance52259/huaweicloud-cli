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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS CommitSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CommitSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS CommitSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
