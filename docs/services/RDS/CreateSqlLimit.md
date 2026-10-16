# CreateSqlLimit

新增SQL限流

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --db_name
    required    string    body    数据库名称。
  --max_concurrency
    required    integer    body    同时执行的SQL数量，小于等于0表示不限制，默认为0，取值范围（-1~50000）。
  --max_waiting
    required    integer    body    最大等待时间，单位为秒。
  --query_id
    optional    integer    body    由SQL的语法解析树计算出的内部哈希码，默认为0，取值范围（-9223372036854775808~ 9223372036854775807）。
  --query_string
    optional    string    body    SQL语句的文本形式。（注：query_id与query_string只可以存在一个）
  --search_path
    optional    string    body    为不是模式限定的名称设置模式搜索顺序，默认为public。
```

## 请求示例

1. 执行 `hcloud RDS CreateSqlLimit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateSqlLimit --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_name": "value",
    "max_concurrency": 1,
    "max_waiting": 1,
    "query_id": 1,
    "query_string": "value",
    "search_path": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateSqlLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resp": "successful"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
