# StartActions

异步执行可用性诊断或止损任务

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/availability-operation/v1/operation/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --datas.[N].agentIp
    optional    string    body    驱动ID
  --datas.[N].applicationId
    optional    string    body    应用ID
  --datas.[N].instanceId
    optional    string    body    实例ID
  --datas.[N].instanceIp
    optional    string    body    节点IP
  --datas.[N].monitorType
    optional    string    body    应用类型
  --datas.[N].nativeId
    optional    string    body    实例外部ID
  --datas.[N].parent
    optional    string    body    父类型
  --datas.[N].regionId
    optional    string    body    区域ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS StartActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS StartActions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datas": [
      {
        "agentIp": "value",
        "applicationId": "value",
        "instanceId": "value",
        "instanceIp": "value",
        "monitorType": "value",
        "nativeId": "value",
        "parent": "value",
        "regionId": "value"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS StartActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "data": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
