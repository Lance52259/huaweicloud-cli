# ListStackInstances

列举资源栈实例（ListStackInstances）

此API用于列举指定资源栈集下指定局点（region）或指定成员账号（stack_domain_id）或全部资源栈实例

* 可以使用filter作为过滤器，过滤出指定局点（region）或指定成员账号（stack_domain_id）下的资源栈实例
* 可以使用sort_key和sort_dir两个关键字对返回结果按创建时间（create_time）进行排序。给予的sort_key和sort_dir数量须一致，否则返回400。如果未给予sort_key和sort_dir，则默认按照创建时间降序排序。
* 如果指定资源栈集下没有任何资源栈实例，则返回空list
* 支持分页返回。如果响应中存在next_marker，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/stack-sets/{{stack_set_name}}/stack-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --stack_set_name
    required    string    path    资源栈集的名称。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --call_identity
    optional    string    query    仅支持资源栈集权限模式为SERVICE_MANAGED时指定该参数。用于指定用户是以组织管理账号还是成员账号中的服务委托管理员身份调用资源栈集。默认为SELF。
    
    无论指定何种用户身份，创建或部署的资源栈集始终在组织管理账号名下。
      * `SELF` - 以组织管理账号身份调用。
      * `DELEGATED_ADMIN` - 以服务委托管理员身份调用。用户的华为云账号必须在组织中已经被注册为”资源编排资源栈集服务“的委托管理员。
  --filter
    optional    string    query    过滤条件
    
    * 与（AND）运算符使用逗号（，）定义
    * 或（OR）运算符使用竖线（|）定义，OR运算符优先级高于AND运算符
    * 不支持括号
    * 过滤运算符仅支持双等号（==）
    * 过滤参数名及其值仅支持包含大小写英文、数字和下划线
    * 过滤条件中禁止使用分号，如果有分号，则此条过滤会被忽略
    * 一个过滤参数仅能与一个与条件相关，一个与条件中的多个或条件仅能与一个过滤参数相关
  --limit
    optional    integer    query    每页返回的最多结果数量
  --marker
    optional    string    query    分页标记。当一页无法返回所有结果，上一次的请求将返回next_marker以指引还有更多页数，用户可以将next_marker中的值放到此处以查询下一页的信息。此marker只能用于与上一请求指定的相同参数的请求。不指定时默认从第一页开始查询。
  --sort_dir
    optional    array<string>    query    指定升序还是降序
      * `asc` - 升序
      * `desc` - 降序
  --sort_key
    optional    array<string>    query    排序字段，仅支持给予create_time
  --stack_set_id
    optional    string    query    资源栈集（stack_set）的唯一ID。
    
    此ID由资源编排服务在生成资源栈集的时候生成，为UUID。
    
    由于资源栈集名称仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈集，删除，再重新创建一个同名资源栈集。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈集就是我认为的那个，而不是其他队友删除后创建的同名资源栈集。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈集所对应的ID都不相同，更新不会影响ID。如果给予的stack_set_id和当前资源栈集的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud RFS ListStackInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ListStackInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "stack_set_name": "value"
  },
  "query": {
    "call_identity": "value",
    "filter": "value",
    "limit": 1,
    "marker": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "stack_set_id": "value"
  }
}
```

```bash
hcloud RFS ListStackInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack_instances.[N]
    array<string>    资源栈实例列表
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
    "current_count": 2,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  },
  "stack_instances": [
    {
      "create_time": "2023-05-17T15:39:25.210Z",
      "latest_stack_set_operation_id": "3fef5d3e-27b6-44e8-9769-1d7262bd9430",
      "region": "cn-north-7",
      "stack_domain_id": "6cbcca2a2f114a63841bdbc7a19b7b09",
      "stack_id": "ea6a4f0e-ee8a-494e-b12a-8be4a1e65af2",
      "stack_name": "my_hello_world_stack",
      "stack_set_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_set_name": "my_hello_world_stack_set",
      "status": "OPERATION_COMPLETE",
      "update_time": "2023-05-18T16:39:25.210Z"
    },
    {
      "create_time": "2023-05-15T15:39:25.210Z",
      "latest_stack_set_operation_id": "fb5e781e-a27d-46e2-9954-242753857a9f",
      "region": "cn-north-7",
      "stack_domain_id": "6cbcca2a2f114a63841bdbc7a19b7b12",
      "stack_id": "4abf1770-2760-4339-9c18-427fa115db6a",
      "stack_name": "my_hello_world_stack",
      "stack_set_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_set_name": "my_hello_world_stack_set",
      "status": "OPERATION_FAILED",
      "status_message": "Deploy stack failed",
      "update_time": "2023-05-16T16:39:25.210Z"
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
