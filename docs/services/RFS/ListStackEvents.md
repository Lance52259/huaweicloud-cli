# ListStackEvents

列举资源栈事件（ListStackEvents）

此API用于列举资源栈某一次或全部的部署事件

* 如果给予deployment_id，则会将deployment_id作为查询条件，返回对应某一次部署的资源栈事件；如果不给予deployment_id，则返回全量的资源栈事件
* 如果给定的deployment_id对应的部署不存在，则返回404
* 可以使用filter作为过滤器，过滤出指定事件类型（event_type）、资源类型（resource_type）、资源名称（resource_name）的资源栈事件
* 可以使用field选择数据应返回的属性，属性事件类型（event_type）不可配置，一定会返回，可选择的属性有逝去时间（elapsed_seconds）、事件消息（event_message）、 资源ID键（resource_id_key）、资源ID值（resource_id_value）、资源键（resource_key）、资源类型（resource_type）、资源名称（resource_name）和时间戳（timestamp）
* 事件返回将以时间降序排列
* 支持分页返回。如果响应中存在next_marker，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/events`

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
  --deployment_id
    optional    string    query    标识部署的唯一ID，此ID由资源编排服务在触发部署、回滚等操作时生成，为UUID。
  --field
    optional    string    query    选择的属性名称
    
    * 属性名仅支持包含大小写英文、数字和下划线
    * 多个属性名称之间以逗号（,）分隔
  --filter
    optional    string    query    过滤条件      
    * 与（AND）运算符使用逗号（，）定义
    * 或（OR）运算符使用竖线（|）定义，OR运算符优先级高于AND运算符
    * 不支持括号
    * 过滤运算符仅支持等号（==）
    * 过滤参数名及其值仅支持包含大小写英文、数字和下划线
    * 过滤条件中禁止使用分号，如果有分号，则此条过滤会被忽略
    * 一个过滤参数仅能与一个与条件相关，一个与条件中的多个或条件仅能与一个过滤参数相关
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

1. 执行 `hcloud RFS ListStackEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ListStackEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "stack_name": "value"
  },
  "query": {
    "deployment_id": "value",
    "field": "value",
    "filter": "value",
    "limit": 1,
    "marker": "value",
    "stack_id": "value"
  }
}
```

```bash
hcloud RFS ListStackEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack_events.[N]
    array<string>    资源栈事件列表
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
  "page_info": {
    "current_count": "5,",
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  },
  "stack_events": [
    {
      "event_message": "Apply required resource success. ",
      "event_type": "LOG",
      "time": "2023-05-17T11:56:47Z"
    },
    {
      "event_message": "Apply complete! Resources: 1 added, 0 changed, 0 destroyed.",
      "event_type": "SUMMARY",
      "time": "2023-05-17T11:56:45Z"
    },
    {
      "elapsed_seconds": 8,
      "event_message": "huaweicloud_vpc.vpc: Creation complete after 8s [id=38d617da-9b7f-4550-9ff7-d0e271dd4735]",
      "event_type": "CREATION_COMPLETE",
      "resource_id_key": "id",
      "resource_id_value": "38d617da-9b7f-4550-9ff7-d0e271dd4735",
      "resource_name": "vpc",
      "resource_type": "huaweicloud_vpc",
      "time": "2023-05-17T11:56:40Z"
    },
    {
      "event_message": "huaweicloud_vpc.vpc: Creating...",
      "event_type": "CREATION_IN_PROGRESS",
      "resource_name": "vpc",
      "resource_type": "huaweicloud_vpc",
      "time": "2023-05-17T11:56:32Z"
    },
    {
      "event_message": "Creating required resource now",
      "event_type": "LOG",
      "time": "2023-05-17T11:56:31Z"
    }
  ]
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
