# CancelResourcesSubscription

功能描述：客户购买包年/包月资源后，支持客户退订包年/包月实例。退订资源实例包括资源续费部分和当前正在使用的部分，退订后资源将无法使用

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/orders/subscriptions/resources/unsubscribe`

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

1. 执行 `hcloud BSSINTL CancelResourcesSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL CancelResourcesSubscription --skeleton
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
hcloud BSSINTL CancelResourcesSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_ids.[N]
    array<string>    客户退订订单ID的列表信息。
  fail_resource_infos.[N].error_code
    string    状态码。
  fail_resource_infos.[N].error_msg
    string    错误描述信息。
  fail_resource_infos.[N].resource_id
    string    资源ID。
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
