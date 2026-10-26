# ListMergeChangesTrees

获取变更文件列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes-trees`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeChangesTrees/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeChangesTrees/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeChangesTrees/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
