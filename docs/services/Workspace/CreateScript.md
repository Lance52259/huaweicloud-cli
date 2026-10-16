# CreateScript

新增脚本。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    脚本内容。
  --name
    required    string    body    脚本名称。
  --type
    required    string    body    脚本类型：POWERSHELL/BAT/SHELL。
  --description
    optional    string    body    描述。
  --version
    optional    string    body    脚本版本。
```

## 请求示例

1. 执行 `hcloud Workspace CreateScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "type": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_id
    string    脚本ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "script_id": "xxx122"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
