# PublishApi

通过OpenAPI文件或者Swagger文件创建API发布任务

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`POST /v1/open-apis/publish`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud APIExplorer PublishApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer PublishApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "open_apis": [
      {
        "content": "value",
        "file_name": "value",
        "language": "value"
      }
    ],
    "product_short": "value",
    "regions": [
      {
        "endpoint": "value",
        "region_id": "value"
      }
    ]
  }
}
```

```bash
hcloud APIExplorer PublishApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
