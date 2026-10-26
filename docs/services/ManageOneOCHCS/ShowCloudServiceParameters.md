# ShowCloudServiceParameters

查询云服务参数信息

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
- 请求方式：`GET /rest/cmdb/v2/cloud-service/params/{{paramName}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --paramName
    required    string    path    扩展参数名称
  --indexNames
    optional    string    query    云服务标识
  --pageNo
    optional    integer    query    当前页
  --pageSize
    optional    integer    query    分页大小
  --regionCode
    optional    string    query    区域编码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "paramName": "value"
  },
  "query": {
    "indexNames": "value",
    "pageNo": 1,
    "pageSize": 1,
    "regionCode": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "cloudServiceId": "A3D29F11A7B23F359C017939A9F2A113",
      "cloudServiceIndexName": "indexName",
      "paramId": "A3D29F11A7B23F359C017939A9F2A112",
      "paramName": "paramName",
      "paramValue": "paramValue",
      "regionCode": "regionCode",
      "regionId": "A3D29F11A7B23F359C017939A9F2A111"
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
