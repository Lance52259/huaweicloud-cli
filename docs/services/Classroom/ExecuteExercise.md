# ExecuteExercise

习题判题

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/assemble/exercise/{{exercise_id}}/judge`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user-token
    optional    string    header    具体调用者的用户token
  --exercise_id
    required    string    path    需判题的习题id
  --code_answer
    required    string    body    习题作答（需Base64编码）
  --notify_url
    required    string    body    判题结束后的回调url
  --output_type
    required    string    body    结果返回类型
  --timeout
    optional    integer    body    代码超时时间
```

## 请求示例

1. 执行 `hcloud Classroom ExecuteExercise --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ExecuteExercise --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code_answer": "value",
    "notify_url": "value",
    "output_type": "value",
    "timeout": 1
  },
  "path": {
    "exercise_id": "value"
  }
}
```

```bash
hcloud Classroom ExecuteExercise --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  judgement_id
    string    判题任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "judgement_id": "9a780fd55cd64333b668ba26132629d2"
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
