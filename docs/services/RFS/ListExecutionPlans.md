# ListExecutionPlans

列举执行计划（ListExecutionPlans）

列举当前局点下用户指定资源栈下所有的执行计划

  * 默认按照生成时间降序排序，最新生成的在最前
  * 如果指定的资源栈下没有任何执行计划，则返回空list
  * 如果指定的资源栈不存在，则返回404
  * 支持分页返回。如果响应中存在next_marker，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
ListExecutionPlans返回的只有摘要信息（具体摘要信息见ListExecutionPlansResponseBody），如果用户需要详细的执行计划元数据请调用GetExecutionPlanMetadata

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/execution-plans`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --stack_name
    required    string    path    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --limit
    optional    integer    query    每页返回的最多结果数量
  --marker
    optional    string    query    分页标记。当一页无法返回所有结果，上一次的请求将返回next_marker以指引还有更多页数，用户可以将next_marker中的值放到此处以查询下一页的信息。此marker只能用于与上一请求指定的相同参数的请求。不指定时默认从第一页开始查询。
  --stack_id
    optional    string    query    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud RFS ListExecutionPlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ListExecutionPlans --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "stack_name": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "stack_id": "value"
  }
}
```

```bash
hcloud RFS ListExecutionPlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_plans.[N]
    array<string>    执行计划列表。默认按照生成时间降序排序，最新生成的在最前
  page_info.next_marker
    string    向后分页标识符。如果存在，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    本页显示的条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_plans": [
    {
      "create_time": "2023-05-15T15:39:25Z",
      "description": "my third execution plan",
      "execution_plan_id": "b3e7e15f-f96b-4190-94f4-bb8120f8c4dc",
      "execution_plan_name": "my_third_execution_plan",
      "stack_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_name": "my_hello_world_stack",
      "status": "AVAILABLE"
    },
    {
      "create_time": "2023-05-15T15:32:45Z",
      "description": "my second execution plan",
      "execution_plan_id": "3ca87537-8d5c-4c9d-9292-d19068aaacbb",
      "execution_plan_name": "my_second_execution_plan",
      "stack_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_name": "my_hello_world_stack",
      "status": "APPLIED"
    },
    {
      "create_time": "2023-05-15T12:23:38Z",
      "description": "my first execution plan",
      "execution_plan_id": "8c1fb31d-9eec-4ce3-a4e6-fd07059cec83",
      "execution_plan_name": "my_first_execution_plan",
      "stack_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_name": "my_hello_world_stack",
      "status": "CREATION_FAILED",
      "status_message": "Failed to init workflow due to bad template. Error: Invalid variable name A name must start with a letter or underscore and may contain only letters, digits, underscores, and dashes."
    }
  ],
  "page_info": {
    "current_count": 3,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
