# DeleteReal3DProduct

删除实景三维成果影像。仅当成果影像状态为“available”时才可以删除。该接口执行后，成果影像状态更新为“deleting”。在完成删除后成果影像将被删除，且数据不可恢复。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`DELETE /v1/real3d/products/{{product_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --product_id
    required    string    path    成果影像ID。
  --
    optional    object    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMap DeleteReal3DProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap DeleteReal3DProduct --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "product_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMap DeleteReal3DProduct --cli-profile=profileName --cli-jsonInput=request.json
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
true
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
