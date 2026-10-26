# ShowCIClass

查询指定资源类型

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/classes/{{className}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --className
    required    string    path    资源类型标识。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCIClass --cli-profile=profileName --className=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attrs": [
    {
      "decimalDigit": 0,
      "defaultValue": null,
      "dimensionType": null,
      "displayName": {
        "en_US": "ID",
        "zh_CN": "ID"
      },
      "enumInfo": [],
      "length": 0,
      "mandatory": true,
      "maxValue": null,
      "minValue": null,
      "name": "id",
      "preset": true,
      "regExpress": null,
      "type": "uuid",
      "unique": true,
      "unit": null,
      "writeable": false
    }
  ],
  "category": "PhysicalDevice",
  "description": null,
  "displayName": {
    "en_US": "xxx",
    "zh_CN": "xx"
  },
  "icon": "",
  "name": "test1",
  "preset": false
}
```

## 常见错误码

该云服务暂无内置错误码数据。
