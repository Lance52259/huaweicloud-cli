# CancelResourcesSubscription

客户购买包年/包月资源后，支持客户退订包年/包月实例。退订资源实例包括资源续费部分和当前正在使用的部分，退订后资源将无法使用。

客户在费用中心退订已购买的包年包月资源请参见[这里](https://support.huaweicloud.com/usermanual-billing/zh-cn_topic_0083138805.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   首先要成功支付包年/包月产品，产生一条开通成功的包年/包月资源，才能进行退订。
>-   调用接口后，如果某个主资源有对应的从资源，系统会将主资源和从资源一起退订，主资源的从资源信息可以通过调用[查询客户包年/包月资源列表](https://support.huaweicloud.com/api-oce/api_order_00021.html)接口获取。
>-   注意：如ECS主机挂载新购的云硬盘，但此硬盘不是该ECS主资源的从资源，主从资源信息必须以调用[查询客户包年/包月资源列表](https://support.huaweicloud.com/api-oce/api_order_00021.html)接口获取的信息为准。
>-   调用该接口后，您还可以调用“[查询退款订单的金额详情](查询退款订单的金额详情.md)”接口查询退订订单对应的金额来自哪些订单。
>-   该接口支持5天无理由全额退订，具体规则请参见“[退订规则说明](https://support.huaweicloud.com/usermanual-billing/unsubscription_topic_20000081.html)”。
>-   您正在退订使用中的资源，请仔细确认资源信息和退款信息。未放入回收站的资源退订后无法恢复，若您要保留资源，仅退订未使用的续费周期，请退订续费周期。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/orders/subscriptions/resources/unsubscribe`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_ids.[N]
    required    array<string>    body    资源ID列表。 最大支持1次性输入10个资源ID，只能输入主资源ID。 哪些资源是主资源请根据“查询客户包年/包月资源列表”接口响应参数中的“is_main_resource”来标识。
  --unsubscribe_type
    required    integer    body    退订类型，取值如下： 1：退订资源及其已续费周期。2：只退订资源已续费周期，不退订资源。
  --unsubscribe_reason
    optional    string    body    退订原因，一般由客户输入。
  --unsubscribe_reason_type
    optional    integer    body    退订理由分类，取值如下： 1：产品不好用2：产品功能无法满足需求3：不会操作/操作过于复杂4：对服务不满意5：其他
```

## 请求示例

1. 执行 `hcloud BSS CancelResourcesSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS CancelResourcesSubscription --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resource_ids": [
      {}
    ],
    "unsubscribe_reason": "value",
    "unsubscribe_reason_type": 1,
    "unsubscribe_type": 1
  }
}
```

```bash
hcloud BSS CancelResourcesSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_ids.[N]
    array<string>    客户退订订单ID的列表信息。
  fail_resource_infos.[N].error_code
    string    状态码。 具体请参见状态码。
  fail_resource_infos.[N].error_msg
    string    错误描述信息。
  fail_resource_infos.[N].resource_id
    string    |参数名称：资源ID| |参数约束及描述：资源ID|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fail_resource_infos": [],
  "order_ids": [
    "CS19040119281JMYC"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
