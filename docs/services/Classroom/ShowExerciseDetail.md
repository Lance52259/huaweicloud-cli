# ShowExerciseDetail

查询单个习题详情

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v1/assemble/exercise/{{exercise_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --exercise_id
    required    string    path    需查询的习题id
```

## 请求示例

```bash
hcloud Classroom ShowExerciseDetail --cli-profile=profileName --exercise_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    习题id
  name
    string    习题名称
  description
    string    习题描述
  difficult.id
    string    难度id
  difficult.name
    string    难度名称
  difficult.degree
    integer    难度等级
  exercise_type
    integer    习题类型编号
  exercise_type_name
    string    习题类型名称
  order_count
    integer    习题库里习题编号
  test_case_description
    string    测试用例描述
  knowledge_point.[N].id
    string    知识点id
  knowledge_point.[N].name
    string    知识点名称
  knowledge_point.[N].sequence
    integer    知识点顺序编号
  judge_type
    integer    判题类型
  exercise_data.exercise_code_resource.id
    string    习题内容存储id
  exercise_data.exercise_code_resource.polymeric_resource_id
    string    资源聚合id
  exercise_data.exercise_code_resource.content
    string    习题内容
  exercise_data.exercise_code_resource.code_answer
    string    参考答案
  exercise_data.exercise_case_resource.[N].id
    string    测试用例存储id
  exercise_data.exercise_case_resource.[N].polymeric_resource_id
    string    资源聚合id
  exercise_data.exercise_case_resource.[N].input_file
    string    用例输入
  exercise_data.exercise_case_resource.[N].output_file
    string    用例输出
  exercise_data.exercise_case_resource.[N].index
    integer    用例顺序位置
  exercise_data.exercise_case_resource.[N].input_type
    string    用例类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "desc",
  "difficult": {
    "degree": 1,
    "id": "fcd50af2b83b11e9be8dfa163eaf585c",
    "name": "1星"
  },
  "exercise_data": {
    "exercise_case_resource": {
      "id": "25fdc7dd6433bf8be25941e4e60bb38c",
      "index": 0,
      "input_file": "1 2",
      "input_type": null,
      "output_file": "3",
      "polymeric_resource_id": "4948dfd7d7654b8ca4c0935b59e0bd2e"
    },
    "exercise_code_resource": {
      "code_answer": "codeAnswer",
      "content": "content",
      "id": "155491aa08cbc8c66ddff507066b3f92",
      "polymeric_resource_id": "4948dfd7d7654b8ca4c0935b59e0bd2e"
    }
  },
  "exercise_type": 1,
  "exercise_type_name": "c",
  "id": "2abf9be737c411ed8895fa163eb30021",
  "judge_type": 0,
  "knowledge_point": [
    {
      "id": "b2a5a983d373435b90de7e35bff3ce5a",
      "name": "sdfsfasd",
      "sequence": 458
    }
  ],
  "name": "softwareTestC",
  "order_count": 1,
  "test_case_description": "testCaseDesc"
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
