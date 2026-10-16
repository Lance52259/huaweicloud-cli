# AssociateIssues

分支关联工作项

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/projects/issues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --branch
    required    string    body    分支名
  --project_id
    required    string    body    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  --related_id.[N]
    required    array<string>    body    工作项id
  --repo_id
    required    string    body    仓库id
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo AssociateIssues/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AssociateIssues/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "branch": "value",
    "project_id": "value",
    "related_id": [
      {}
    ],
    "repo_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo AssociateIssues/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
