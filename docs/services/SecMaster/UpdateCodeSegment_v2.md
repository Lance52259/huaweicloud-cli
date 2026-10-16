# UpdateCodeSegment

更新代码片段

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/code-segments/{{code_segment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --code_segment_id
    required    string    path    代码片段 ID
  --workspace_id
    required    string    path    工作空间ID
  --code
    optional    string    body    代码片段
  --code_segment_name
    optional    string    body    代码段名称
  --description
    optional    string    body    代码段描述信息
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateCodeSegment/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateCodeSegment/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code": "value",
    "code_segment_name": "value",
    "description": "value"
  },
  "path": {
    "code_segment_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateCodeSegment/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code_segment_id
    string    UUID
  project_id
    string    项目ID
  workspace_id
    string    工作空间ID
  code_segment_name
    string    代码段名称
  description
    string    代码段描述信息
  code
    string    代码片段
  create_by
    string    Iam用户ID
  create_time
    integer    毫秒时间戳
  update_by
    string    Iam用户ID
  update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "limit 1",
  "code_segment_id": "ff724887-bfc6-4aef-bca4-d1034a7874b8",
  "code_segment_name": "test ",
  "create_by": "test_user",
  "create_time": 1768384489051,
  "description": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "update_by": "test_user",
  "update_time": 1768384489051,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
