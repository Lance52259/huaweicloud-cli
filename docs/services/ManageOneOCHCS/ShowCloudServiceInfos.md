# ShowCloudServiceInfos

查询云服务信息

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/unifiedlicense/v1/cloudservices`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --condition
    optional    string    query    查询条件。参见#/definitions/RequestLicenseQueryCloudServiceCondition
  --pageNo
    optional    integer    query    页码。
  --pageSize
    optional    integer    query    每页大小。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCloudServiceInfos --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "cloudServices": [
      {
        "azId": "",
        "azName": "",
        "connectAbnormalReason": null,
        "connectStatus": -1,
        "currentSystemMode": 2,
        "lastConnectCostTime": 0,
        "lastConnectTime": 0,
        "offeringServiceName": "hws.service.type.xxxx",
        "regionId": "region_id",
        "regionName": "region_name",
        "systemId": "test_system_id",
        "systemName": "system_name",
        "systemSupportMode": 3,
        "trialExpiryTime": 1768226446864
      }
    ],
    "regionNames": [
      "region_name"
    ],
    "totalNums": 59
  },
  "message": "success",
  "retCode": "00000000",
  "retDesc": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
