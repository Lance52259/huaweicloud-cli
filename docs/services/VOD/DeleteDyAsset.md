# DeleteDyAsset

## 典型场景 ##
  斗鱼删除桶文件及媒资表数据。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asset/customization/object`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    query    obs桶名称
  --object
    required    array<string>    query    obs文件路径，不包含桶名
  --callback_url
    optional    string    query    回调地址
  --session_context
    optional    string    query    用户透传信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD DeleteDyAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteDyAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "callback_url": "value",
    "object": [
      "value1"
    ],
    "session_context": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD DeleteDyAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
