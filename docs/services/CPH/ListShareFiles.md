# ListShareFiles

查询共享存储指定路径下的文件列表，该功能仅在支持共享存储的云手机规格上可实现。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/servers/share-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --path
    required    string    query    待查询的目录名称，
    可以包含大小写字母、数字、“.”、“+”、“-”、“_”、“/”、"="；必须以“/”开头，并且不能只包含“/”；不能包含“../”、“//”等。
    示例：/data/data
  --server_ids
    required    string    query    云手机服务器ID列表，多个服务器ID用逗号（,）分隔。
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~50（默认值为50）。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
```

## 请求示例

1. 执行 `hcloud CPH ListShareFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListShareFiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value",
    "server_ids": "value"
  }
}
```

```bash
hcloud CPH ListShareFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "server_id": "203a7243181646b190047ade6bfd882d"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
