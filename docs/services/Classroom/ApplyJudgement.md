# ApplyJudgement

下发判题任务，根据回调地址、代码来源、源代码文本、语言类型、超时时长、输出类型，触发后台代码编译运行和判题

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/enablement/judgements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --code_type
    required    string    body    代码来源：inline（源代码）
  --notify_url
    required    string    body    第三方指定的判题结果回调url，取值来源于伙伴通道“判题管理配置”-“接口管理”中设置的回调地址相同
  --output_type
    required    string    body    结果返回类型：sysout（标准输出）、fileout（以文件形式输出）、imgout（以图片形式输出）、caseout（用例运行返回）、judgeout（用例对比返回）
  --runtime_type
    required    string    body    支持语言类型：java、c、cpp、python、javaScript
  --source_code
    required    string    body    源代码，需Base64编码
  --description
    optional    string    body    任务描述
  --testcases.[N].input
    optional    string    body    用例数据输入
  --testcases.[N].output
    optional    string    body    用例数据期望输出
  --timeout
    optional    integer    body    代码运行超时时间，单位为秒
```

## 请求示例

1. 执行 `hcloud Classroom ApplyJudgement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Classroom ApplyJudgement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code_type": "value",
    "description": "value",
    "notify_url": "value",
    "output_type": "value",
    "runtime_type": "value",
    "source_code": "value",
    "testcases": [
      {
        "input": "value",
        "output": "value"
      }
    ],
    "timeout": 1
  }
}
```

```bash
hcloud Classroom ApplyJudgement --cli-profile=profileName --cli-jsonInput=request.json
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
