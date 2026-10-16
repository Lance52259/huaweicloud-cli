# ListSnapshots

查询快照列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/list-snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --connection_id
    required    string    path    连接id
  --end_at
    required    integer    query    结束时间
  --module
    required    integer    query    锁类型， 检查死锁为2
  --start_at
    required    integer    query    开始时间
  --cur_page
    optional    integer    query    当前页码，第一次查询的时候默认值为1
  --per_page
    optional    integer    query    每页返回的数量，默认值为10
```

## 请求示例

1. 执行 `hcloud DAS ListSnapshots --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSnapshots --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_at": 1,
    "module": 1,
    "per_page": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    integer    snapshot编号
  items.[N].status
    integer    表示状态，0表示等待，1表示正在运行，2表示失败，3表示成功
  items.[N].create_at
    integer    创建时间
  items.[N].find_lock
    integer    是否发现锁，1表示发现了锁，0表示没有
  items.[N].happen_at
    integer    发生锁的时间
  count
    integer    snapshot的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "create_at": 1752111119275,
      "find_lock": 1,
      "happen_at": 1752111106000,
      "id": 32,
      "status": 3
    },
    {
      "create_at": 1752031504558,
      "find_lock": 0,
      "id": 29,
      "status": 3
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
