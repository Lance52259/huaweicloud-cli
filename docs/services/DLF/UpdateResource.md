# UpdateResource

修改资源

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/resources/{{resource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --resource_id
    required    string    path    资源id.
  --dependFiles.[N]
    optional    array<string>    body    -
  --desc
    optional    string    body    -
  --directory
    optional    string    body    资源所在目录
  --location
    optional    string    body    资源文件所在OBS路径
  --name
    optional    string    body    -
  --type
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud DLF UpdateResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLF UpdateResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dependFiles": [
      {}
    ],
    "desc": "value",
    "directory": "value",
    "location": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

```bash
hcloud DLF UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
