# ShowExtensionEvaluation

查询插件评价

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/feedback/evaluation`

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
hcloud CloudIDE ShowExtensionEvaluation --cli-profile=profileName --extension_id=value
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
        "evaluation": {
          "commentator": {
            "deletedTime": 0,
            "domainId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
            "domainName": "xxxxxxxxxxxxxxxxxxxxxxxxx",
            "id": "45616456dsadaw1231dsa65dsa156",
            "name": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx"
          },
          "count": 1,
          "create_time": "2022-08-03 19:40:08",
          "extension_id": "17c341ee-797e-4824-aec5-6fafb3c0eced",
          "extension_name": "CodeArtsIDEOnline-tomcat",
          "id": 334,
          "publisher": {
            "publisher_id": "a6f6b0c8-31c8-4ffd-a4b8-482c894f13cc",
            "publisher_name": "adashen"
          },
          "status": 1,
          "text": "测试3"
        },
        "evaluationReply": [
          {
            "commentator": {
              "deletedTime": 0,
              "domainId": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
              "domainName": "xxxxxxxxxxxxxxxxxxxxxxxxx",
              "id": "ff46a666ff6c4ca99fcfe2abf64e3ab9",
              "name": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx"
            },
            "create_time": "2022-08-03 19:40:59",
            "evaluation_id": 334,
            "extension_id": "17c341ee-797e-4824-aec5-6fafb3c0eced",
            "extension_name": "CodeArtsIDEOnline-tomcat",
            "id": 116,
            "publisher": {
              "publisher_id": "45616456dsadaw1231dsa65dsa156",
              "publisher_name": "adashen"
            },
            "reply_to": {
              "deletedTime": 0,
              "domainName": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx",
              "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx",
              "name": "xxxxxxxxxxxxxxxxxxxxxxxxxxxx"
            },
            "status": 1,
            "text": "测试4"
          }
        ]
      }
    ],
    "items_before": 0,
    "size": 30,
    "total_items_count": 5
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
