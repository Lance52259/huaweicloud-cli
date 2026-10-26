# ShowCategoryList

查询插件分类

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/extension/category`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE ShowCategoryList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE ShowCategoryList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE ShowCategoryList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
