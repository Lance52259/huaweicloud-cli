# AddTagV2

新建标签

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库主键id
  --ref
    required    string    body    分支名称
  --tag_name
    required    string    body    标签名称
  --message
    optional    string    body    备注
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo AddTagV2/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddTagV2/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "message": "value",
    "ref": "value",
    "tag_name": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddTagV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.name
    string    标签名称
  result.message
    string    备注
  result.commit.id
    string    提交对应的SHA id
  result.commit.short_id
    string    提交对应的短SHA id
  result.commit.created_at
    string    创建时间
  result.commit.title
    string    提交标题
  result.commit.parent_ids.[N]
    array<string>    父提交id
  result.commit.message
    string    提交信息
  result.commit.author_name
    string    作者
  result.commit.committer_name
    string    提交作者
  result.commit.committed_date
    string    提交时间
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "commit": {
      "author_name": "repo",
      "committed_date": "2022-03-08T03:14:39.000Z",
      "committer_name": "repo",
      "created_at": "2022-03-08T03:14:39.000Z",
      "id": "3b68902cf0eb7de3d5c8757e4a990bc3fe0af349",
      "message": "新建文件",
      "parent_ids": [
        "08618c900a4048aae7e4cd88913d3d521eae02eb"
      ],
      "short_id": "3b68902c",
      "title": "新建文件"
    },
    "message": "test message",
    "name": "test_tag_name"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
