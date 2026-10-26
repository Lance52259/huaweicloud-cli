# ListAppTypes

查询应用类型列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/types`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    限制每页显示的条目数量,范围1-50。
  --name
    optional    string    query    应用类型名称。
  --start
    optional    integer    query    分页查询的起始位置。
  --type_id
    optional    string    query    类型 id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAppTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAppTypes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "type_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAppTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actual_total": 2,
  "total": 2,
  "types": [
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345asdfg",
      "name": "big data1"
    },
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345tgtgtgtgt",
      "name": "big data2"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
