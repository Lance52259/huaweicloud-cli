# ShowMockData

根据Yaml中API返回的示例获取模拟数据

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v1/mock/{{product_short}}/{{api_name}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud APIExplorer ShowMockData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ShowMockData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIExplorer ShowMockData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
