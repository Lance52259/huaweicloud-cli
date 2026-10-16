# UpdateProcessor

更新算子

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/data/processors/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    算子ID
  --config.command
    optional    string    body    启动命令
  --description
    optional    string    body    描述
  --image_repo_id
    optional    integer    body    镜像仓库id。如需修改镜像，image_repo_id需同时传入
  --image_version
    optional    integer    body    镜像仓库版本号。如需修改镜像，image_repo_id需同时传入
  --visibility
    optional    string    body    可见范围
```

## 请求示例

1. 执行 `hcloud Octopus UpdateProcessor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateProcessor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "command": "value"
    },
    "description": "value",
    "image_repo_id": 1,
    "image_version": 1,
    "visibility": "value"
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus UpdateProcessor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
