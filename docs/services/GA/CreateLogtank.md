# CreateLogtank

创建云日志。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --logtank.log_group_id
    required    string    body    云日志服务提供的日志组ID。
  --logtank.log_stream_id
    required    string    body    云日志服务提供的日志流ID。
  --logtank.resource_id
    required    string    body    开启云日志的资源ID。
  --logtank.resource_type
    required    string    body    云日志的资源类型。
    取值范围：
    LISTENER：监听器
```

## 请求示例

1. 执行 `hcloud GA CreateLogtank --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateLogtank --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "logtank": {
      "log_group_id": "value",
      "log_stream_id": "value",
      "resource_id": "value",
      "resource_type": "value"
    }
  }
}
```

```bash
hcloud GA CreateLogtank --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "logtank": {
    "created_at": "2019-01-08T01:21:37Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "log_group_id": "0b43cca4-a11a-4444-8ac5-2feee53a48ab",
    "log_stream_id": "43afe287-2a2d-4bf2-a67d-8a027b9ed80c",
    "project_id": "644056c6947343d498427218e271b545",
    "resource_id": "78d425da-4d5f-422f-b13b-40aa3f49bc55",
    "resource_type": "LISTENER",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
