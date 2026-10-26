# DeleteComponentsInCloudServiceV3

删除云服务部署信息下的服务信息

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
- 请求方式：`DELETE /rest/cmdb/v3/cloud-services/{{id}}/micro-services/{{indexNames}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    云服务标识，通过查询云服务信息接口获取该参数值
  --indexNames
    required    string    path    微服务索引，多个用逗号分隔
```

## 请求示例

```bash
hcloud ManageOneOCHCS DeleteComponentsInCloudServiceV3 --cli-profile=profileName --id=value --indexNames=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
