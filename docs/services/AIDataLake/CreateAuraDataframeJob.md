# CreateAuraDataframeJob

创建Dataframe Job。
用户通过此接口在指定端点创建Dataframe Job。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-dataframe-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：Endpoint名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：作业名称。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --agency_name
    optional    string    body    **参数解释**：委托名称。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --config
    optional    string    body    **参数解释**：Aura dataframe Job作业类型的配置信息 。 
    **约束限制**：不涉及。
    **取值范围**：不涉及
    **默认取值**：不涉及。
  --config.entrypoint
    optional    string    body    **参数解释**：运行作业主脚本。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024个字符。
    **默认取值**：不涉及。
  --config.job_config.cpu
    optional    integer    body    **参数解释**：CPU数量（单位：毫核） 
    **约束限制**：不涉及。
    **取值范围**：300~100000，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.gpu
    optional    integer    body    **参数解释**：GPU配置，卡数。 
    **约束限制**：不涉及。
    **取值范围**：1~8，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.memory
    optional    integer    body    **参数解释**：内存配置（单位：兆字节） 
    **约束限制**：不涉及。
    **取值范围**：500~204800，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.npu
    optional    integer    body    **参数解释**：NPU配置，卡数。 
    **约束限制**：不涉及。
    **取值范围**：1~8，包含边界值。
    **默认取值**：不涉及。
  --config.runtime_env.dependency_dir.[N]
    optional    array<string>    body    **参数解释**：作业依赖的zip包路径。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --config.runtime_env.env_vars.{*}
    optional    string    body    **参数解释**：作业运行环境变量。 
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024。
    **默认取值**：不涉及。
  --config.runtime_env.pip.[N]
    optional    array<string>    body    **参数解释**：作业运行依赖的软件包列表。 
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024。
    **默认取值**：不涉及。
  --config.runtime_env.python_version
    optional    string    body    **参数解释**：作业运行Dataframe版本号。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --config.runtime_env.working_dir
    optional    string    body    **参数解释**：作业运行工作目录。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateAuraDataframeJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateAuraDataframeJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "config": {
      "entrypoint": "string",
      "job_config": {
        "cpu": 0,
        "gpu": 0,
        "memory": 0,
        "npu": 0
      },
      "runtime_env": {
        "dependency_dir": [
          {}
        ],
        "env_vars": {
          "{*}": "value"
        },
        "pip": [
          {}
        ],
        "python_version": "3.10，3.11",
        "working_dir": "string"
      }
    },
    "description": "description",
    "endpoint_name": "endpoint1",
    "name": "string"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateAuraDataframeJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：作业ID。 
    **约束限制**：不涉及。
    **取值范围**：不涉及
    **默认取值**：不涉及。
  status
    string    **参数解释**：作业状态。 
    **约束限制**：不涉及。
    **取值范围**：不涉及
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ac8111bf-3601-xxxx-xxxx-b41d3e636a4e",
  "status": "RUNNING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
