# ShowControlItemInfos

查询控制项列表信息

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/unifiedlicense/v1/controlitems`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --condition
    optional    string    query    查询条件，详情见#/definitions/ControlItemRequestCondition
  --pageNo
    optional    integer    query    页码。
  --pageSize
    optional    integer    query    每页大小。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowControlItemInfos --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "controlItemInfos": [
      {
        "azId": "",
        "azName": "",
        "belongSoftware": "ENGINE",
        "belongType": "1",
        "excessesAlarmId": "",
        "excessesTime": 0,
        "expiryTime": 1767139200000,
        "gracePeriodRemainingDays": 82,
        "gracePeriodTime": 1772323200000,
        "isSendThresholdAlarm": true,
        "itemCode": "test_code_001",
        "itemDetails": [],
        "itemName": "test_code_001_name",
        "itemType": 1,
        "licenseExpiryRemainingDays": 22,
        "preExcessesAlarmId": "",
        "preExcessesThreshold": 90,
        "regionId": "test_regionId",
        "regionName": "test_regionName",
        "remainDay": 22,
        "serviceExpiryRemainingDays": -1,
        "serviceExpiryTime": 0,
        "startTime": 0,
        "systemId": "test_systemId",
        "total": 1,
        "used": 1,
        "usedDetailList": [],
        "usedDetailStr": "",
        "usedLink": ""
      }
    ],
    "regionNames": [
      "test_regionName"
    ],
    "totalNums": 1
  },
  "message": "success",
  "retCode": "00000000",
  "retDesc": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
