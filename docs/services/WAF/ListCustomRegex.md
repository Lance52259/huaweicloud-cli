# ListCustomRegex

查询正则库下正则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}/regexes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --regex_set_id
    required    string    path    正则库ID
  --limit
    optional    integer    query    -
  --name
    optional    string    query    正则名称（模糊匹配）
  --offset
    optional    integer    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListCustomRegex --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListCustomRegex --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "regex_set_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListCustomRegex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].id
    string    正则ID
  items.[N].name
    string    正则名称
  items.[N].regex_expression
    string    正则表达式
  items.[N].create_time
    integer    创建时间（毫秒时间戳）
  items.[N].update_time
    integer    更新时间（毫秒时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": 0,
      "id": "string",
      "name": "string",
      "regex_expression": "string",
      "update_time": 0
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
