# UnfreezeSubCustomers

功能描述：解冻伙伴子客户

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/unfreeze`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_ids.[N]
    required    array<string>    body    需要解冻的客户账号ID列表。 您可以调用查询客户列表接口获取customer_id。
  --reason
    required    string    body    解冻原因。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见查询云经销商列表。如果需要查询云经销商的子客户列表，必须携带该字段。除此之外，此参数不做处理。
  --unfreeze_type
    optional    string    body    |参数名称：解冻类型| |参数的约束及描述：该参数非必填，解冻类型，支持枚举| |ACCOUNT：解冻账号，ACCOUNT_AND_RESOURCE：解冻账号与资源|
```

## 请求示例

1. 执行 `hcloud BSSINTL UnfreezeSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL UnfreezeSubCustomers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "customer_ids": [
      {}
    ],
    "indirect_partner_id": "value",
    "reason": "value",
    "unfreeze_type": "value"
  }
}
```

```bash
hcloud BSSINTL UnfreezeSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_details.[N].error_code
    string    返回码。具体请参见状态码。 注意，此时返回的状态码全部为200。
  error_details.[N].error_msg
    string    返回码的描述信息。
  error_details.[N].id
    string    标识ID。该参数对应的是customer_ids。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
