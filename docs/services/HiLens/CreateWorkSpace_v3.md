# CreateWorkSpace

创建一个工作空间，其中工作空间名不能与已有的重复

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    body    企业项目id，默认为0
  --enterprise_project_name
    required    string    body    企业项目名，默认为default
  --name
    required    string    body    工作空间名
  --description
    optional    string    body    工作空间描述
```

## 请求示例

1. 执行 `hcloud HiLens CreateWorkSpace/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens CreateWorkSpace/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "enterprise_project_name": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HiLens CreateWorkSpace/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "ertertert1111"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
