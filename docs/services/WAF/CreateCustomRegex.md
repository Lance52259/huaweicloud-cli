# CreateCustomRegex

向指定正则库添加正则条目

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}/regexes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --regex_set_id
    required    string    path    正则库ID
  --name
    required    string    body    正则名称
  --regex_expression
    required    string    body    正则表达式
```

## 请求示例

```bash
hcloud WAF CreateCustomRegex --cli-profile=profileName --project_id=value --regex_set_id=value --name=value --regex_expression=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    正则ID
  name
    string    正则名称
  regex_expression
    string    正则表达式
  create_time
    integer    创建时间（毫秒时间戳）
  update_time
    integer    更新时间（毫秒时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "id": "string",
  "name": "string",
  "regex_expression": "string",
  "update_time": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
