# DeleteMicroserviceRouteRule

删除灰度发布策略。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`DELETE /v3/{{project_id}}/govern/route-rule/microservices/{{service_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    required    string    header    企业项目ID
  --x-engine-id
    required    string    header    微服务引擎的实例ID
  --service_name
    required    string    path    微服务名称
  --app_id
    optional    string    query    所属应用，不填默认为default应用
  --environment
    optional    string    query    所属环境，不填表示<空>环境
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSE DeleteMicroserviceRouteRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE DeleteMicroserviceRouteRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "service_name": "value"
  },
  "query": {
    "app_id": "value",
    "environment": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE DeleteMicroserviceRouteRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    结果信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "Result": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
