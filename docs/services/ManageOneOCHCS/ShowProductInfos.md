# ShowProductInfos

查询产品信息

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/unifiedlicense/v1/products`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --condition
    optional    string    query    查询条件。参见#/definitions/RequestLicenseQueryProductCondition
  --pageNo
    optional    integer    query    页码。
  --pageSize
    optional    integer    query    每页大小。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowProductInfos --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    数据/异常详情
  data.products
    array    查询到的产品信息
  data.products.azId
    string    可用分区ID
  data.products.azName
    string    可用分区名称
  data.products.connectAbnormalReason
    string    连接异常原因
  data.products.connectStatus
    integer    连接状态；-1：不展示 0：异常，1：正常
  data.products.currentSystemMode
    integer    系统支持的模式：1.产品；2.云服务；3.产品&云服务
  data.products.esn
    string    系统ESN
  data.products.gracePeriodRemainingDays
    integer    宽限剩余天数
  data.products.gracePeriodTime
    integer    宽限日期
  data.products.isSupportRevoke
    boolean    产品许可必填，是否支持失效文件
  data.products.lastConnectCostTime
    integer    最后一次连接花费时间
  data.products.lastConnectTime
    integer    最后一次连接时间戳
  data.products.licenseExpiryRemainingDays
    integer    License过期剩余天数
  data.products.licenseExpiryTime
    integer    License过期时间
  data.products.productCode
    string    产品编码
  data.products.regionId
    string    Region ID
  data.products.regionName
    string    Region名称
  data.products.serviceExpiryRemainingDays
    integer    维保过期剩余天数
  data.products.serviceExpiryTime
    integer    维保过期时间
  data.products.systemId
    string    系统标识
  data.products.systemName
    string    系统名称/产品名称，国际化key
  data.products.systemSupportMode
    integer    系统支持的模式：1.产品；2.云服务；3.产品&云服务
  data.products.trialExpiryTime
    integer    License试用过期时间
  data.regionNames
    array    查询到的所有Region名称
  data.totalNums
    integer    查询到的产品信息条数
  message
    string    国际化信息
  retCode
    string    业务结果编码
  retDesc
    string    业务结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "products": [
      {
        "azId": "string",
        "azName": "string",
        "connectAbnormalReason": "string",
        "connectStatus": 0,
        "currentSystemMode": 0,
        "esn": "string",
        "gracePeriodRemainingDays": 0,
        "gracePeriodTime": 0,
        "isSupportRevoke": true,
        "lastConnectCostTime": 0,
        "lastConnectTime": 0,
        "licenseExpiryRemainingDays": 0,
        "licenseExpiryTime": 0,
        "productCode": "string",
        "regionId": "string",
        "regionName": "string",
        "serviceExpiryRemainingDays": 0,
        "serviceExpiryTime": 0,
        "systemId": "string",
        "systemName": "string",
        "systemSupportMode": 0,
        "trialExpiryTime": 0
      }
    ],
    "regionNames": [
      "string"
    ],
    "totalNums": 0
  },
  "message": "string",
  "retCode": "string",
  "retDesc": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "retCode": "00000003",
  "retDesc": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
