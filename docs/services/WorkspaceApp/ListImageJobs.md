# ListImageJobs

该接口用于查询租户的异步任务执行情况。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/image-server-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_type
    required    string    query    job类型：
    * `CREATE_SERVER` - 创建镜像实例
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `DELETE_SERVER` - 删除镜像实例
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --status
    optional    string    query    job状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 完成
    * `FAILED` - 失败
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListImageJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListImageJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListImageJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    任务ID。
  items.[N].job_type
    string    job类型。
    * `CREATE_SERVER` - 创建镜像实例
    * `CREATE_SERVER_IMAGE` - 构建镜像
    * `DELETE_SERVER` - 删除镜像实例
  items.[N].begin_time
    string    任务创建时间。
  items.[N].end_time
    string    任务结束时间。
  items.[N].status
    string    job状态。
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS - 完成
    * `FAILED` - 失败
  items.[N].sub_jobs_total
    integer    子任务总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "id": "1",
      "job_type": "createServer",
      "status": "WAITING",
      "sub_jobs_total": 10
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
