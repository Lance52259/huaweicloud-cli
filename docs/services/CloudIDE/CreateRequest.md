# CreateRequest

create a code generation request.

if agent receives a code generation request, it will:
- record the request into mysql,
- decompose the request into `topn` tasks.
- send the tasks to kafka.

if agent receives a duplicated code generation request, it will not decompose request and send to kafka.

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/code-generation/request`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --model_id
    optional    string    query    choose the model
  --request_type
    optional    string    query    An enumeration.
    - function
    - rawtext
  --resubmit
    optional    boolean    query    if `resubmit` is true, the de-duplication will be ignored
  --scenario
    optional    string    query    the scenario of code content
  --topn
    optional    integer    query    the number of samples
  --language
    required    string    body    code language
  --above_text
    optional    string    body    the text above the cursor
  --context
    optional    string    body    context
  --docstring
    optional    string    body    docstring
  --following_text
    optional    string    body    the text following the cursor
  --ide_type
    optional    string    body    the type of ide
  --ide_version
    optional    string    body    the version of ide
  --plugin_version
    optional    string    body    the version of plugin
  --signature
    optional    string    body    signature
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateRequest --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateRequest --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "above_text": "def add(x, y)",
    "context": "    return x + y",
    "docstring": "sum two numbers",
    "following_text": "value",
    "ide_type": "pycharm professional",
    "ide_version": "2022.1.3",
    "language": "python",
    "plugin_version": "v0.1.0",
    "signature": "def add(x, y):"
  },
  "query": {
    "model_id": "value",
    "request_type": "value",
    "resubmit": true,
    "scenario": "value",
    "topn": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateRequest --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    the unique id of the request
  status
    string    An enumeration.
    - created
    - dispatched
    - completed
    - timeout
    - unknown
  dispatched_task_number
    integer    the number of tasks dispatched successfully
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dispatched_task_number": 0,
  "request_id": "d980c2b5242eb97aa07a1f6645a6793a",
  "status": "created"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
