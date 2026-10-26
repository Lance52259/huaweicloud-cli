# RegisterCloudService

注册云服务,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/mosmservice/v1/services`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --category
    required    string    body    服务分类
  --name
    required    string    body    服务名称
  --region
    required    string    body    服务归属的region
  --serviceType
    required    string    body    服务的具体类型，通常以服务作为类型，填写服务名称
  --alarmMatchKey
    optional    string    body    告警上报匹配字段
  --alarmMatchKeyType
    optional    string    body    告警上报匹配字段类型
  --description
    optional    string    body    服务描述
  --serviceId
    optional    string    body    服务id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterCloudService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterCloudService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarmMatchKey": "value",
    "alarmMatchKeyType": "value",
    "category": "value",
    "description": "value",
    "name": "value",
    "region": "value",
    "serviceId": "value",
    "serviceType": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true,
  "serviceId": "6779263339521952138"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
