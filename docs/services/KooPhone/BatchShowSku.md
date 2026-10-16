# BatchShowSku

实例sku批量查询。
接口返回租户下所有可售实例的规格信息。
根据query参数去查询具体的商品的sku信息。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`GET /v1/instances/sku`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    string    query    0：查询通用云手机sku
```

## 请求示例

```bash
hcloud KooPhone BatchShowSku --cli-profile=profileName --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码
  error_msg
    string    响应信息
  data.bandInfo.cbcSkuId
    string    带宽的sku_id,对应订购接口的bandSkuId
  data.skuSpecResponseList.[N].skuResponses.[N].type
    string    类型，枚举：ENTERPRISE, PERSONAL
  data.skuSpecResponseList.[N].skuResponses.[N].cbcSkuId
    string    实例的sku_id信息，对应订购的instanceSkuId
  data.skuSpecResponseList.[N].skuResponses.[N].name
    string    规格名称
  data.skuSpecResponseList.[N].skuResponses.[N].calcSpec
    string    CPU|内存规格
  data.skuSpecResponseList.[N].skuResponses.[N].storageSpec
    string    存储规格
  data.skuSpecResponseList.[N].skuResponses.[N].specDesc
    string    规格描述
  data.skuSpecResponseList.[N].skuResponses.[N].bandSize
    string    该实例对应的带宽大小，返回类型是个字符串，如"2,4,8"，表示有三种类型带宽可以选
  data.skuSpecResponseList.[N].skuResponses.[N].chargeMode
    integer    '0:包周期 1：按需 2：包周期和按需'
  data.skuSpecResponseList.[N].skuResponses.[N].maxResolution
    string    最高分辨率
  data.skuSpecResponseList.[N].skuResponses.[N].resourceSize
    string    规格步长
  data.skuSpecResponseList.[N].skuResponses.[N].poolInfo.aosp.[N].version
    string    aosp版本号
  data.skuSpecResponseList.[N].skuResponses.[N].poolInfo.aosp.[N].resPoolId
    string    资源池id
  data.skuSpecResponseList.[N].skuResponses.[N].poolInfo.aosp.[N].id
    integer    sku表该数据主键id
  data.skuSpecResponseList.[N].skuResponses.[N].poolInfo.aosp.[N].network
    string    网络类型。取值：EIP, ADN
  data.skuSpecResponseList.[N].skuResponses.[N].poolInfo.aosp.[N].enable
    boolean    是否开启。取值：true, fasle
  data.skuSpecResponseList.[N].regionId
    string    区域id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "bandInfo": {
      "cbcSkuId": "kp.bandwidth",
      "id": "62"
    },
    "skuSpecResponseList": [
      {
        "regionId": "cn-north-7",
        "skuResponses": [
          {
            "bandSize": "4,8",
            "calcSpec": "4vCPUs | 8GB",
            "cbcSkuId": "kp.professional.xlarge.32g.2",
            "chargeMode": 2,
            "maxResolution": "720p",
            "name": "sku_1_xiahui",
            "poolInfo": {
              "aosp": [
                {
                  "id": "40",
                  "resPoolId": "1600087199176311111",
                  "version": "AOSP9"
                }
              ]
            },
            "resourceSize": 120,
            "specDesc": "专业版 | 4核 | 8GB | 32GB存储 | 最高分辨率720p",
            "storageSpec": "32GB",
            "type": "PROFESSIONAL"
          },
          {
            "bandSize": "4",
            "calcSpec": "4vCPUs | 8GB",
            "cbcSkuId": "kp.enterprise.xlarge.32g.2",
            "chargeMode": 2,
            "maxResolution": "720p",
            "name": "sku_5",
            "poolInfo": {
              "aosp": [
                {
                  "id": "58",
                  "resPoolId": "1600087199176322222",
                  "version": "AOSP9"
                }
              ]
            },
            "resourceSize": 100,
            "specDesc": "企业版 | 4核 | 8GB | 32GB存储 | 最高分辨率720p",
            "storageSpec": "32GB",
            "type": "ENTERPRISE"
          }
        ]
      },
      {
        "regionId": "cn-north-208",
        "skuResponses": [
          {
            "bandSize": "4,8",
            "calcSpec": "4vCPUs | 8GB",
            "cbcSkuId": "kp.professional.xlarge.32g.2",
            "chargeMode": 2,
            "maxResolution": "720p",
            "name": "sku_1",
            "poolInfo": {
              "aosp": [
                {
                  "id": "43",
                  "resPoolId": "1600087199176333333",
                  "version": "AOSP9"
                }
              ]
            },
            "resourceSize": 100,
            "specDesc": "专业版 | 4核 | 8GB | 32GB存储 | 最高分辨率720p",
            "storageSpec": "32GB",
            "type": "PROFESSIONAL"
          }
        ]
      },
      {
        "regionId": "cn-southwest-252",
        "skuResponses": [
          {
            "bandSize": "4,8",
            "calcSpec": "4vCPUs | 8GB",
            "cbcSkuId": "kp.professional.xlarge.32g.2",
            "chargeMode": 2,
            "maxResolution": "720p",
            "name": "sku_xingneng_ceshi",
            "poolInfo": {
              "aosp": [
                {
                  "id": "50",
                  "resPoolId": "9223372036854774444",
                  "version": "AOSP9"
                }
              ]
            },
            "resourceSize": 100,
            "specDesc": "专业版 | 4核 | 8GB | 32GB存储 | 最高分辨率720p",
            "storageSpec": "32GB",
            "type": "PROFESSIONAL"
          }
        ]
      }
    ]
  },
  "error_code": "0",
  "error_msg": "return sku messages success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
