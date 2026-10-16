# ShowJobExercises

查询指定作业下的习题信息

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/exercises`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    作业ID。
  --source_from
    required    string    query    作业来源于课堂或课程。 取值范围： classroom:课堂作业 course:课程作业
  --source_id
    required    string    query    课堂ID或者课程ID。
  --limit
    optional    integer    query    每页包含的信息记录数
  --offset
    optional    integer    query    信息记录的起始编号
```

## 请求示例

1. 执行 `hcloud Classroom ShowJobExercises --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ShowJobExercises --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "source_from": "value",
    "source_id": "value"
  }
}
```

```bash
hcloud Classroom ShowJobExercises --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_exercises.[N].exercises.[N].name
    string    习题名称
  group_exercises.[N].exercises.[N].exercise_id
    string    习题ID
  group_exercises.[N].exercises.[N].description
    string    习题描述
  group_exercises.[N].exercises.[N].resource_sub_type
    integer    习题子类型 1：函数c 2：函数c++ 3：函数Java 4：函数Python 5：单人项目java 6：单人项目Hadoop 7：通用 8：企业级软件项目 10：web习题 11：AI习题 12：单选题 13：多选题 14：填空题 15：单人项目C 16：单人项目C++
  group_exercises.[N].exercises.[N].target_score
    integer    习题分值
  group_exercises.[N].type
    string    习题分类
  total
    integer    作业下习题总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_exercises": [
    {
      "exercises": [
        {
          "description": "作业习题",
          "exercise_id": "0529d74ba93040c1a785be4f95bffef2",
          "name": "习题",
          "resource_sub_type": 13,
          "target_score": 50
        }
      ],
      "type": "单选题"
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
