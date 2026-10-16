# ListExercises

查询习题库下习题列表

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/assemble/package/{{package_id}}/exercise/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --package_id
    required    string    path    习题库id
  --filter.difficult_ids.[N]
    optional    array<string>    body    难度id列表
  --filter.exercise_type.[N]
    optional    array<integer>    body    习题类型列表
  --filter.knowledge_point_ids.[N]
    optional    array<string>    body    知识点id列表
  --filter.name
    optional    string    body    需查询的习题名称
  --page_size
    optional    integer    body    每页数量
  --start_index
    optional    integer    body    起始页
```

## 请求示例

1. 执行 `hcloud Classroom ListExercises --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ListExercises --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": {
      "difficult_ids": [
        {}
      ],
      "exercise_type": [
        {}
      ],
      "knowledge_point_ids": [
        {}
      ],
      "name": "value"
    },
    "page_size": 1,
    "start_index": 1
  },
  "path": {
    "package_id": "value"
  }
}
```

```bash
hcloud Classroom ListExercises --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    习题库数量
  data.[N].id
    string    习题id
  data.[N].name
    string    习题名称
  data.[N].difficult.id
    string    难度id
  data.[N].difficult.name
    string    难度名称
  data.[N].difficult.degree
    integer    难度等级
  data.[N].exercise_type
    integer    习题类型编号
  data.[N].exercise_type_name
    string    习题类型名称
  data.[N].order_count
    integer    习题库里习题编号
  data.[N].knowledge_point.[N].id
    string    知识点id
  data.[N].knowledge_point.[N].name
    string    知识点名称
  data.[N].knowledge_point.[N].sequence
    integer    知识点顺序编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "difficult": {
        "degree": 1,
        "id": "fcd50af2b83b11e9be8dfa163eaf585c",
        "name": "1星"
      },
      "exercise_type": 1,
      "exercise_type_name": "c",
      "id": "2abf9be737c411ed8895fa163eb30021",
      "knowledge_point": [
        {
          "id": "b2a5a983d373435b90de7e35bff3ce5a",
          "name": "sdfsfasd",
          "sequence": 458
        }
      ],
      "name": "softwareTestC",
      "order_count": 1
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
