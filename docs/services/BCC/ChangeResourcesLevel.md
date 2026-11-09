# ChangeResourcesLevel

手动更改资源的等级，可能会导致资源的合规结果发生变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resources/resource-level`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --change_type
    required    string    body    change和recover两种枚举
  --resource_ids.[N]
    required    array<string>    body    resource_id的列表
  --resource_level_id
    optional    string    body    资源等级ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ChangeResourcesLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ChangeResourcesLevel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "change_type": "change",
    "resource_ids": [
      {}
    ],
    "resource_level_id": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ChangeResourcesLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    资源ID
  results.[N].result
    string    结果：succeed-成功，failed-失败
  results.[N].message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": "0bc266cf-02c4-48fc-8868-7263b3ae944c",
      "message": null,
      "result": "succeed"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCC.00000006",
  "error_msg": "Failed to check input parameter. Error: not find resources info."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
