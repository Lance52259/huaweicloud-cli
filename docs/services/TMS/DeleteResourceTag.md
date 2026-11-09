# DeleteResourceTag

用于批量移除云服务多个资源的标签，每个资源最多支持移除10个标签，每次最多支持批量操作20个资源。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`POST /v1.0/resource-tags/batch-delete`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resources.[N].resource_id
    required    string    body    资源ID
  --resources.[N].resource_type
    required    string    body    资源类型
  --tags.[N].key
    required    string    body    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --project_id
    optional    string    body    项目ID，resource_type为region级别服务时为必选项。
  --tags.[N].value
    optional    string    body    值。
    最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud TMS DeleteResourceTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS DeleteResourceTag --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "project_id": "string",
    "resources": [
      {
        "resource_id": "string",
        "resource_type": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TMS DeleteResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_resources.[N].resource_id
    string    资源ID。
  failed_resources.[N].resource_type
    string    资源类型。
  failed_resources.[N].error_code
    string    错误码
  failed_resources.[N].error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_resources": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "resource_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
