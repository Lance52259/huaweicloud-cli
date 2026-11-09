# PublishApi

通过OpenAPI文件或者Swagger文件创建API发布任务

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`POST /v1/open-apis/publish`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --open_apis.[N].content
    required    string    body    OpenAPI(Swagger)内容
  --product_short
    required    string    body    产品的简称
  --regions.[N].endpoint
    required    string    body    该region的域名
  --regions.[N].region_id
    required    string    body    region的id
  --open_apis.[N].file_name
    optional    string    body    OpenAPI(Swagger)文件名
  --open_apis.[N].language
    optional    string    body    YAML文件的语言类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIExplorer PublishApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer PublishApi --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "open_apis": [
      {
        "content": "string",
        "file_name": "ecs_v2.yaml",
        "language": "zh-cn"
      }
    ],
    "product_short": "ECS",
    "regions": [
      {
        "endpoint": "ecs.br-iaas-odin1.ulanqab.huawei.com",
        "region_id": "br-iaas-odin1"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIExplorer PublishApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    pushlish apis task id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "0007afed85714bbd848c1c54203945e1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Token expired."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIEXPLORER.1042",
  "error_msg": "You do not have the operation permissions."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
