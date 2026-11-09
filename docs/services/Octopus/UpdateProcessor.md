# UpdateProcessor

更新算子

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/data/processors/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    算子ID
  --config
    optional    string    body    算子配置，更新command参数时，config必传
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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus UpdateProcessor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateProcessor --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": {
      "command": "string"
    },
    "description": "string",
    "image_repo_id": 0,
    "image_version": 0,
    "visibility": "PRIVATE(私有)"
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus UpdateProcessor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
