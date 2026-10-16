# ShowContent

获取指定项目仓库下文件的内容。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/files/{{namespace}}/{{project}}/{{path}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Repo-Auth
    required    string    header    授权名称。
  --namespace
    required    string    path    命名空间ID或者URL编码名称。
  --path
    required    string    path    文件路径，需要将“/”替换为“:”。
  --project
    required    string    path    仓库项目ID，如果含有“/”，需要将“/”替换为“:”。
  --ref
    required    string    query    分支名称或者tag标签名称或者commit sha。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowContent/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowContent/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace": "value",
    "path": "value",
    "project": "value",
    "project_id": "value"
  },
  "query": {
    "ref": "value"
  }
}
```

```bash
hcloud ServiceStage ShowContent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "c3dhZ2dlcjogIjIuMCIKaW5mbzoKICBkZXNjcmlwdGlvbjogIlRoaXMgaXMg\nYSBzYW1wbGUgc2VydmVyIFBldHN0b3JlIHNlcnZlci4iCg==\n",
  "encoding": "base64",
  "path": "src/test/test.yaml",
  "sha": "42bd10476bbde3b44f287e2b8edd971ab4ce2292"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
