# DeleteTags

批量删除标签

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{projectid}}/{{resourcetype}}/{{resourceid}}/tags/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --projectid
    required    string    path    -
  --resourceid
    required    string    path    -
  --resourcetype
    required    string    path    -
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范
  --sys_tags.[N].value
    optional    string    body    值。每个值最大长度255个字符， value需要满足3.2 VALUE字符集规范
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符， value需要满足3.2 VALUE字符集规范
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ASM DeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ASM DeleteTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "projectid": "value",
    "resourceid": "value",
    "resourcetype": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ASM DeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
