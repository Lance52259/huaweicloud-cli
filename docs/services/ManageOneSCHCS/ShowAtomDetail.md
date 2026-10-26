# ShowAtomDetail

计量指标信息详情查询（如果数据量超过100w，建议填写参数region_id）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/metrics/atom/detail`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --end_time
    required    string    body    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --local
    required    string    body    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --meter_id
    required    string    body    计量指标ID。
  --start_time
    required    string    body    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --tenant_id
    required    string    body    VDC ID。
  --tenant_type
    required    string    body    租户类型。取值为：一级VDCID、已删除一级VDCID、租户ID、已删除租户ID、VDCID、已删除VDCID、资源空间Id、企业项目ID
  --time_zone
    required    string    body    时区信息。格式：Asia/Shanghai
  --az_id
    optional    string    body    可用分区ID。
  --is_need_count
    optional    boolean    body    是否需要总数。
  --limit
    optional    integer    body    限制每页显示的条目数量，取值范围：1-100。
  --region_id
    optional    string    body    地域ID。
  --sort_dir
    optional    string    body    排序方向，取值范围asc，desc。默认值为asc。
  --sort_key
    optional    string    body    排序字段。枚举值：startTime，endTime，durTime，meterUsage，meterValue，resourceName，charge，rateValue。默认值为startTime。
  --start
    optional    integer    body    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ShowAtomDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowAtomDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "is_need_count": true,
    "limit": 1,
    "local": "value",
    "meter_id": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ShowAtomDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meterDetails": [
    {
      "charge": "1.555555",
      "durTime": "310725",
      "endTime": "2018-01-07 18:00:00.0",
      "id": null,
      "meterUsage": "1",
      "meterValue": "86.31",
      "meterWays": "hour",
      "rateValue": "10.000000/GB-小时",
      "regionName": "dmlxp",
      "resourceId": "a33ffa33-60b7-494a-802c-285ee48009e7",
      "resourceName": "ljt_user",
      "resourceTypeName": "ecs",
      "startTime": "2018-01-04 03:41:15.0",
      "useTime": "0.15 小时"
    }
  ],
  "meterName": "ECS-CPU",
  "meterType": "interval",
  "meterUnit": "Number-Hour",
  "total": 21
}
```

## 常见错误码

该云服务暂无内置错误码数据。
