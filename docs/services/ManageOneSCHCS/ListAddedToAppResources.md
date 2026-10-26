# ListAddedToAppResources

查询可添加到应用的所有资源。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/basic-resource`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_type
    required    string    query    资源类型（具体值请在这个接口查询：/rest/application/v3.0/application-configs）。
  --app_id
    optional    string    query    应用ID（长度32）。
  --filter
    optional    string    query    过滤参数（格式为：{"name":"123", "id":123"}，并且需要url加密）。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --project_id
    optional    string    query    资源空间 ID。
  --start
    optional    string    query    起始分页，默认值为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAddedToAppResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "app_id": "value",
    "filter": "value",
    "limit": "value",
    "project_id": "value",
    "resource_type": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "name": "resourceName",
      "service_id": "ecs"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "msg": "错误原因"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
