# ShowExpireKeyScanInfo

查询过期Key扫描记录

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/auto-expire/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， start大于等于0
  --status
    optional    string    query    过期key状态
```

## 请求示例

1. 执行 `hcloud DCS ShowExpireKeyScanInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ShowExpireKeyScanInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DCS ShowExpireKeyScanInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].id
    string    扫描ID
  records.[N].instance_id
    string    实例ID
  records.[N].status
    string    状态
  records.[N].scan_type
    string    扫描类型
  records.[N].num
    integer    数量
  records.[N].created_at
    string    创建时间, 格式为: 2023-06-13T13:46:14.771Z
  records.[N].started_at
    string    开始时间, 格式为: 2023-06-13T13:46:14.771Z
  records.[N].finished_at
    string    完成时间, 格式为：2020-06-15T02:21:18.669Z
  instance_id
    string    实例ID
  total
    integer    总数
  count
    integer    统计
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "instance_id": "69f99808-34cd-4ce6-ae73-fd03b261b5f3",
  "records": [
    {
      "created_at": "2023-06-13T13:46:14.771Z",
      "finished_at": "",
      "id": "8476c93a-c3bc-494a-924c-29a2e71ea0d9",
      "instance_id": "69f99808-34cd-4ce6-ae73-fd03b261b5f3",
      "num": 100,
      "scan_type": "auto",
      "started_at": "2023-06-13T13:46:15.113Z",
      "status": "running"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
