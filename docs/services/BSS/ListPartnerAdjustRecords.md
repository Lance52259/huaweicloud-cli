# ListPartnerAdjustRecords

伙伴在伙伴销售平台查询向客户及关联的云经销商（二级经销商）拨款或回收的调账记录。

伙伴登录伙伴中心，在“拨款”或“回收”页面，单击“调账记录”，可以查看一级经销商为二级经销商调账的记录。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v3/accounts/partner-accounts/adjust-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_id
    optional    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)获取customer_id。为空表示查询所有的调账记录。不为空表示仅查询与该客户相关的调账记录。此参数不携带或携带值为空时，默认查询所有客户的调账记录。 说明： 此处的客户包含伙伴的子客户，以及华为云总经销商关联的云经销商（二级经销商）。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商（二级经销商）的子客户调账记录时，需携带此参数；除此之外，此参数不做处理。否则只能查询自己的子客户调账记录。
  --limit
    optional    integer    query    每页的显示条数。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --operation_time_begin
    optional    string    query    调账起始时间。UTC时间，格式为：2016-03-28T14:45:38Z。此参数不携带或携带值为空时，不作为筛选条件。
  --operation_time_end
    optional    string    query    调账截止时间。UTC时间，格式为：2016-03-28T14:45:38Z。此参数不携带或携带值为空时，不作为筛选条件。
  --operation_type
    optional    string    query    操作类型。SOURCE_OPERATION_BEADJUST：拨款,SOURCE_OPERATION_BERETRIEVE：回收,SOURCE_OPERATION_BEUNBIND：解绑回收,此参数不携带或携带值为空时，默认查询所有类型。
  --trans_id
    optional    string    query    事务ID。此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListPartnerAdjustRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListPartnerAdjustRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_time_begin": "value",
    "operation_time_end": "value",
    "operation_type": "value",
    "trans_id": "value"
  }
}
```

```bash
hcloud BSS ListPartnerAdjustRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].customer_id
    string    客户账号ID。
  records.[N].customer_name
    string    客户名称。
  records.[N].operation_type
    string    调账类型。 SOURCE_OPERATION_BEADJUST：拨款SOURCE_OPERATION_BERETRIEVE：回收SOURCE_OPERATION_BEUNBIND：解绑回收
  records.[N].amount
    string    调账的总金额。
  records.[N].currency
    string    币种。 CNY：人民币
  records.[N].apply_scene
    string    使用场景。
  records.[N].operation_time
    string    调账操作的时间。 UTC时间，格式为：2016-03-28T14:45:38Z
  records.[N].measure_id
    integer    调账单位。 1：元
  records.[N].trans_id
    string    事务ID。
  records.[N].memo
    string    备注。
  total_count
    integer    返回总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "amount": "671.0",
      "apply_scene": null,
      "currency": "CNY",
      "customer_id": "0549d1c9de00d50e0fe9c00f8d684880",
      "customer_name": "groot_cn_subbp24",
      "measure_id": 1,
      "operation_time": "2020-06-15T04:21:49Z",
      "operation_type": "SOURCE_OPERATION_BEADJUST",
      "trans_id": "AD2020061504210203c128"
    }
  ],
  "total_count": 352
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
