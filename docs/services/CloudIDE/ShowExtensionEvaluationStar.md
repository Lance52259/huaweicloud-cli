# ShowExtensionEvaluationStar

查询插件评星

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/feedback/star`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --extension_id
    required    string    query    插件id
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
```

## 请求示例

```bash
hcloud CloudIDE ShowExtensionEvaluationStar --cli-profile=profileName --extension_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "empty": false,
    "items": [
      {
        "comment": "1111111",
        "commentator": {
          "deletedTime": 0,
          "domainId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
          "domainName": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
        },
        "create_time": "2022-02-17 09:35:31",
        "extension_id": "17c341ee-797e-4824-aec5-6fafb3c0eced",
        "id": 74,
        "last_updated": "2022-04-11 16:52:12",
        "stars": 5,
        "status": "VALIDATED"
      },
      {
        "comment": "4分",
        "commentator": {
          "deletedTime": 0,
          "domainId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
          "domainName": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
        },
        "create_time": "2022-02-17 09:41:24",
        "extension_id": "17c341ee-797e-4824-aec5-6fafb3c0eced",
        "id": 75,
        "last_updated": "2022-02-17 09:41:24",
        "stars": 4,
        "status": "VALIDATED"
      }
    ],
    "items_before": 0,
    "size": 30,
    "total_items_count": 3
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
