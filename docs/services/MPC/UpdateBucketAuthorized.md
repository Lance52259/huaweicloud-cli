# UpdateBucketAuthorized

对OBS桶进行授权或取消授权，媒体处理服务仅拥有已授权桶的读写权限。（暂不支持KMS加密桶的授权）


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/authority`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    body    桶名
  --operation
    required    string    body    操作标记，取值[0,1]，0表示取消授权，1表示授权
  --project_id
    optional    string    body    租户Id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC UpdateBucketAuthorized --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC UpdateBucketAuthorized --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket": "value",
    "operation": "value",
    "project_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC UpdateBucketAuthorized --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10209",
  "error_msg": "Invalid input or output OBS path."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
