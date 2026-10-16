# ShowMockData

根据Yaml中API返回的示例获取模拟数据

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v1/mock/{{product_short}}/{{api_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --api_name
    required    string    path    api名称
  --product_short
    required    string    path    api产品短名
  --status_code
    required    integer    query    状态码
  --number
    optional    integer    query    该状态码的第几个示例
  --region_id
    optional    string    query    region信息
  --version
    optional    string    query    api版本号
```

## 请求示例

1. 执行 `hcloud APIExplorer ShowMockData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ShowMockData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "api_name": "value",
    "product_short": "value"
  },
  "query": {
    "number": 1,
    "region_id": "value",
    "status_code": 1,
    "version": "value"
  }
}
```

```bash
hcloud APIExplorer ShowMockData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"faces\":[{\"bounding_box\":{\"top_left_x\":11,\"top_left_y\":19,\"width\":95,\"height\":95}}]}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
