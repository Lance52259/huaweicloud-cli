# BatchDeleteResourceShareTags

删除资源共享实例指定的标签。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/{{resource_share_id}}/tags/delete`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
  --tags.[N].key
    required    string    body    标签"键"的标识符或名称。
  --tags.[N].value
    optional    string    body    标签"键"对应的"值"。您可以将标签的值设置为空字符串，但不能设置为null。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM BatchDeleteResourceShareTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM BatchDeleteResourceShareTags --skeleton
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
    "resource_share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM BatchDeleteResourceShareTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
