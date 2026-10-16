# UpdateWorkSpace

更改工作空间信息，暂时只能更改描述

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --description
    required    string    body    工作空间描述
```

## 请求示例

```bash
hcloud HiLens UpdateWorkSpace/v3 --cli-profile=profileName --project_id=value --workspace_id=value --description=value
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
  "workspace_id": "19a1ef99f8ed4d4ab38be5085adaf84a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
