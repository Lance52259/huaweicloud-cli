# RegisterBucket

用户主动授权OBS桶的操作权限给DLI服务, 用于保存用户作业的checkpoint、作业的运行日志等。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/dli/obs-authorize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --obs_buckets.[N]
    required    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud DLI RegisterBucket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RegisterBucket --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "obs_buckets": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RegisterBucket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "以下OBS桶授权成功, bucket1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.19005",
  "error_msg": "请求中包含已授权的OBS桶请首先过滤掉已经授权的OBS桶"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
