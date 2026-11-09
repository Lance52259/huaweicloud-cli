# BatchCreateDeleteTags

批量创建和删除标签。此API为历史API，请优先使用《 创建云连接实例标签》、《 创建带宽包标签》、《 删除云连接实例标签》、《 删除带宽包标签》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`POST /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
  --action
    optional    string    body    动作。|- create：创建。 delete：删除。
  --tags.[N].key
    optional    string    body    键
  --tags.[N].value
    optional    string    body    值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC BatchCreateDeleteTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC BatchCreateDeleteTags/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC BatchCreateDeleteTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
