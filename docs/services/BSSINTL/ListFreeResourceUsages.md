# ListFreeResourceUsages

功能描述：客户在自建平台根据资源项维度查询资源包使用量。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/payments/free-resources/usages/details/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --free_resource_ids.[N]
    required    array<string>    body    资源项ID列表，每个最大64字节。 资源项ID，一个资源包中会含有多个资源项，一个使用量类型对应一个资源项。资源项ID来自查询资源包列表接口的响应。
```

## 请求示例

1. 执行 `hcloud BSSINTL ListFreeResourceUsages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListFreeResourceUsages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "free_resource_ids": [
      {}
    ]
  }
}
```

```bash
hcloud BSSINTL ListFreeResourceUsages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  free_resources.[N].free_resource_id
    string    资源项ID，一个资源包中会含有多个资源项，一个使用量类型对应一个资源项。
  free_resources.[N].free_resource_type_name
    string    资源项类型名称。
  free_resources.[N].quota_reuse_cycle
    integer    重置周期，只有quota_reuse_mode为可重置，该字段才有意义。 1：小时2：天3：周4：月5：年
  free_resources.[N].quota_reuse_cycle_type
    integer    重置周期类别，只有quota_reuse_mode为可重置，该字段才有意义。 1：按自然周期重置是指重置周期是按照自然月/年来重置，例如如果周期是月，按自然周期重置，表示每个月的1号重置。 2：按订购周期重置。是指重置周期是按照订购时间来重置，例如如果周期是月，按订购周期重置，15号订购了该套餐，表示每个月的15号重置。
  free_resources.[N].usage_type_name
    string    使用量类型名称。
  free_resources.[N].start_time
    string    开始时间，格式UTC。 如果quota_reuse_mode为可重置，则此时间为当前时间所在的重置周期的开始时间。如果quota_reuse_mode为不可重置，则此时间为订购实例的生效时间。
  free_resources.[N].end_time
    string    结束时间，格式UTC。 如果quota_reuse_mode为可重置，则此时间为当前时间所在的重置周期的结束时间。如果quota_reuse_mode为不可重置，则此时间为订购实例的失效时间。
  free_resources.[N].amount
    number    资源剩余额度，针对可重置资源包，是指当前重置周期内的剩余量。
  free_resources.[N].original_amount
    number    资源原始额度，针对可重置资源包，是指每个重置周期内的总量。
  free_resources.[N].measure_id
    integer    度量单位，免费资源套餐额度度量单位。您可以调用查询度量单位列表接口获取。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "free_resources": [
    {
      "amount": 100,
      "end_time": "2021-05-31T15:59:59Z",
      "free_resource_id": "d4463497-991b-439d-9ab6-23f9ed197fe9",
      "free_resource_type_name": "test1",
      "measure_id": 37,
      "original_amount": 100,
      "quota_reuse_cycle": 4,
      "quota_reuse_cycle_type": 1,
      "start_time": "2021-04-30T03:30:56Z",
      "usage_type_name": "时长"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
