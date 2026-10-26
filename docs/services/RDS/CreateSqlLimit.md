# CreateSqlLimit

新增SQL限流

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RDS CreateSqlLimit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateSqlLimit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS CreateSqlLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resp": "successful"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
