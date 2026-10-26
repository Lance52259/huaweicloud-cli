# ShowCSMCIInstance

查询单个资源实例。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/instances/{{className}}/{{instanceId}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --className
    required    string    path    资源类型名称。
  --instanceId
    required    string    path    资源实例ID。
  --contentSelector
    optional    string    query    要返回的字段，默认返回所有字段，格式：["attr1","attr2"]。
  --groupName
    optional    string    query    要返回的属性所属属性组名称，默认不返回属性组属性。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowCSMCIInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCSMCIInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "className": "value",
    "instanceId": "value"
  },
  "query": {
    "contentSelector": "value",
    "groupName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowCSMCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "class_Id": 1194,
  "class_Name": "SYS_DataCenter",
  "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
  "last_Modified": 1496731510502,
  "name": "shanghai",
  "remark": ""
}
```

## 常见错误码

该云服务暂无内置错误码数据。
