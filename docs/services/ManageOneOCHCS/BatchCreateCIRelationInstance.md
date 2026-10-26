# BatchCreateCIRelationInstance

批量创建资源关系实例,单次最多创建20条资源实例数据。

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
- 请求方式：`POST /rest/cmdb/v1/instances/relations/{{relationName}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --relationName
    required    string    path    资源关系名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS BatchCreateCIRelationInstance --cli-profile=profileName --relationName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": 1
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
