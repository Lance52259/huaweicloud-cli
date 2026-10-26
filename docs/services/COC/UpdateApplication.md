# UpdateApplication

修改应用。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/applications/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    应用ID。
  --name
    required    string    body    修改的应用名称。
  --description
    optional    string    body    描述。
  --is_collection
    optional    boolean    body    是否收藏。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "is_collection": true,
    "name": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    修改的应用id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
