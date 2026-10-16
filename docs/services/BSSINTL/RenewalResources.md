# RenewalResources

功能描述：客户的包年包/月资源即将到期时，可进行包年/包月资源的续订

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/orders/subscriptions/resources/renew`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --period_num
    required    integer    body    周期数目： 如果是月，目前支持1-11如果是年，目前支持1-3
  --period_type
    required    integer    body    周期类型： 2：月3：年
  --resource_ids.[N]
    required    array<string>    body    资源ID列表。 只支持传入主资源ID，最多10个资源ID。 哪些资源是主资源请根据“查询客户包年/包月资源列表”接口响应参数中的“is_main_resource”来标识。
  --is_auto_pay
    optional    integer    body    是否自动支付。 0：否1：是 不填写的话，默认值是0，不自动支付。
```

## 请求示例

1. 执行 `hcloud BSSINTL RenewalResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL RenewalResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": 1,
    "period_num": 1,
    "period_type": 1,
    "resource_ids": [
      {}
    ]
  }
}
```

```bash
hcloud BSSINTL RenewalResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_ids.[N]
    array<string>    续订资源生成的订单ID的列表。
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
