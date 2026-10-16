# ListProgramVersionIterations

查询项目空间版本已经添加的迭代

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/versions/{{program_version_id}}/iterations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id
  --program_version_id
    required    string    path    项目空间版本id
  --iteration_name
    optional    string    query    迭代名称
  --iteration_status_id
    optional    integer    query    迭代状态ID
  --limit
    optional    integer    query    每页数量，最大为100
  --offset
    optional    integer    query    偏移量
  --sort_dir
    optional    string    query    排序顺序asc,desc
  --sort_key
    optional    string    query    排序字段,支持iteration_name|iteration_status|done_ratio|begin_time|end_time|project_name排序，
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProgramVersionIterations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramVersionIterations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value",
    "program_version_id": "value"
  },
  "query": {
    "iteration_name": "value",
    "iteration_status_id": 1,
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ProjectMan ListProgramVersionIterations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  iterations.[N].iteration_id
    string    项目空间关联的项目迭代id
  iterations.[N].iteration_name
    string    版本名称
  iterations.[N].description
    string    迭代描述
  iterations.[N].end_time
    integer    版本开始时间,长整型时间戳
  iterations.[N].begin_time
    integer    版本结束时间,长整型时间戳
  iterations.[N].program_version_id
    string    空间版本id
  iterations.[N].status.id
    string    状态id
  iterations.[N].status.name
    string    状态id对应的值
  iterations.[N].project.project_name
    string    项目名称
  iterations.[N].project.project_id
    string    项目id
  iterations.[N].done_ratio
    string    完成度
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "iterations": [
    {
      "begin_time": 1639238400000,
      "description": "创建版本样例",
      "done_ratio": 0,
      "end_time": 1639238400000,
      "iteration_id": "12334",
      "iteration_name": "创建版本样例",
      "program_version_id": "cd359c38bf324c36ac7304b46307f442",
      "project": {
        "project_id": "58d9050550c847c89885c1797a718b0c",
        "project_name": "创建项目12"
      },
      "status": "string"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
