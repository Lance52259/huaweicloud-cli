# ListMergeChangesTrees

获取变更文件列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes-trees`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    string    path    MR长id
  --repository_id
    required    integer    path    仓库主键id
  --commit_id
    optional    string    query    commit的id
  --view
    optional    string    query    是否为简易视图
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeChangesTrees/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeChangesTrees/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": "value",
    "repository_id": 1
  },
  "query": {
    "commit_id": "value",
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeChangesTrees/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.tree.[N].title
    string    分段路径
  result.tree.[N].level
    integer    路径级别
  result.tree.[N].file_path
    string    当前级别全路径
  result.tree.[N].file_type
    string    文件类型
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "tree": [
        {
          "file_path": "qwdasasdfasd",
          "file_type": "file",
          "level": 1,
          "title": "qwdasasdfasd"
        }
      ]
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
