# ShowCategoryList

查询插件分类

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/extension/category`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_num
    optional    integer    query    页码
  --page_size
    optional    integer    query    分页大小
  --scene_name
    optional    string    query    场景名称
  --support_ide
    optional    integer    query    支持的ide
  --type
    optional    integer    query    数据来源
```

## 请求示例

1. 执行 `hcloud CloudIDE ShowCategoryList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE ShowCategoryList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "page_num": 1,
    "page_size": 1,
    "scene_name": "value",
    "support_ide": 1,
    "type": 1
  }
}
```

```bash
hcloud CloudIDE ShowCategoryList --cli-profile=profileName --cli-jsonInput=request.json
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
        "category": "Programming Languages",
        "id": 17,
        "scene_name": "cloudide",
        "support_ide": 48,
        "type": 0
      },
      {
        "category": "Snippets",
        "id": 18,
        "scene_name": "cloudide",
        "support_ide": 16,
        "type": 0
      }
    ],
    "items_before": 0,
    "size": 100,
    "total_items_count": 20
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
