# UpdateBucketAuthorized

对OBS桶进行授权或取消授权，媒体处理服务仅拥有已授权桶的读写权限。（暂不支持KMS加密桶的授权）


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/authority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud MPC UpdateBucketAuthorized --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC UpdateBucketAuthorized --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud MPC UpdateBucketAuthorized --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
