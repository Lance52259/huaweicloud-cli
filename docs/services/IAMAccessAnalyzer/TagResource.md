# TagResource

向指定资源添加标签。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/{{resource_type}}/{{resource_id}}/tags/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源的唯一标识符。
  --resource_type
    required    string    path    资源类型。
    - analyzers：分析器
  --tags.[N].key
    required    string    body    标签键。
  --tags.[N].value
    required    string    body    与标签键关联的字符串值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer TagResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer TagResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer TagResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
