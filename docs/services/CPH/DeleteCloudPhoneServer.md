# DeleteCloudPhoneServer

删除云手机服务器，仅可以删除按需购买的云手机服务器，最多删除十台。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/cloud-phone/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_ids.[N]
    required    array<string>    body    云手机服务器id列表。
```

## 请求示例

1. 执行 `hcloud CPH DeleteCloudPhoneServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH DeleteCloudPhoneServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH DeleteCloudPhoneServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3648acdc113a44d39a95f95bf3b8b01e",
  "request_id": "1564567b8bab40f34711234cb80d8574"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
