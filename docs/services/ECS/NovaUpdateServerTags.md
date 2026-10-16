# NovaUpdateServerTags

为云服务器添加tags。

需在客户端通过以下HTTP header指定微版本号：X-OpenStack-Nova-API-Version: 2.26。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/{{project_id}}/servers/{{server_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --tags.[N]
    required    array<string>    body    云服务器tag列表。
    
    tag个数不超过50，每个tag不超过80个字符。
    
    只能包含数字、字母、中划线“-”、下划线“_”。
```

## 请求示例

1. 执行 `hcloud ECS NovaUpdateServerTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaUpdateServerTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaUpdateServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N]
    array<string>    弹性云服务器tag列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    "baz",
    "foo",
    "qux"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
