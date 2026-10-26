# DeleteCIInstanceTableAttrs

批量删除资源实例表格属性值,单次最多删除20条资源实例数据。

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
- 请求方式：`DELETE /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}/{{pathId}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --className
    required    string    path    资源类型名称
  --instanceId
    required    string    path    资源实例ID
  --pathId.[N]
    required    array<string>    path    资源实例的表格属性资源ID
  --tableAttrName
    required    string    path    表格属性名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "className": "value",
    "instanceId": "value",
    "pathId.[N]": [
      "value1"
    ],
    "tableAttrName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
