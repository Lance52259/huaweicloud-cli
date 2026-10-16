# ShowStackInstance

获取资源栈实例（ShowStackInstance）

用户可以使用此API获取资源栈实例的详细信息，包括关联资源栈名称与id，创建时间，参数覆盖等

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/stack-sets/{{stack_set_name}}/stack-instances/{{stack_instance_addr}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --stack_instance_addr
    required    string    path    资源栈实例的唯一地址。该地址由region和stack_domain_id通过"/"（转义后为%2f或%2F）拼接而成。该地址在domain_id+region+stack_set_name下唯一。
  --stack_set_name
    required    string    path    资源栈集的名称。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --call_identity
    optional    string    query    仅支持资源栈集权限模式为SERVICE_MANAGED时指定该参数。用于指定用户是以组织管理账号还是成员账号中的服务委托管理员身份调用资源栈集。默认为SELF。
    
    无论指定何种用户身份，创建或部署的资源栈集始终在组织管理账号名下。
      * `SELF` - 以组织管理账号身份调用。
      * `DELEGATED_ADMIN` - 以服务委托管理员身份调用。用户的华为云账号必须在组织中已经被注册为”资源编排资源栈集服务“的委托管理员。
  --stack_set_id
    optional    string    query    资源栈集（stack_set）的唯一ID。
    
    此ID由资源编排服务在生成资源栈集的时候生成，为UUID。
    
    由于资源栈集名称仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈集，删除，再重新创建一个同名资源栈集。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈集就是我认为的那个，而不是其他队友删除后创建的同名资源栈集。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈集所对应的ID都不相同，更新不会影响ID。如果给予的stack_set_id和当前资源栈集的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud RFS ShowStackInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ShowStackInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "stack_instance_addr": "value",
    "stack_set_name": "value"
  },
  "query": {
    "call_identity": "value",
    "stack_set_id": "value"
  }
}
```

```bash
hcloud RFS ShowStackInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack_set_id
    string    资源栈集（stack_set）的唯一ID。
    
    此ID由资源编排服务在生成资源栈集的时候生成，为UUID。
    
    由于资源栈集名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈集，删除，再重新创建一个同名资源栈集。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈集就是我以为的那个，而不是被其他队友删除后创建的同名资源栈集。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈集所对应的ID都不相同，更新不会影响ID。如果给予的stack_set_id和当前资源栈集的ID不一致，则返回400
  stack_set_name
    string    资源栈集（stack_set）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  status
    string    资源栈实例的状态
    
    * `WAIT_IN_PROGRESS` - 资源栈实例等待操作中
    * `CANCEL_COMPLETE` - 资源栈实例操作取消完成
    * `OPERATION_IN_PROGRESS` - 资源栈实例操作中
    * `OPERATION_FAILED` - 资源栈实例操作失败
    * `INOPERABLE` - 资源栈实例不可操作
    * `OPERATION_COMPLETE` - 资源栈实例操作完成
  status_message
    string    在资源栈实例状态为`INOPERABLE`或`OPERATION_FAILED`时，会显示简要的错误信息总结以供debug
  stack_id
    string    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
  stack_name
    string    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  stack_domain_id
    string    资源栈实例所关联的资源栈所在的租户ID
  latest_stack_set_operation_id
    string    最新一次部署该资源栈实例的资源栈集操作ID
    
    此ID由资源编排服务在生成资源栈集操作的时候生成，为UUID
  region
    string    资源栈实例所关联的资源栈所在的区域
  create_time
    string    资源栈实例的创建时间，格式为YYYY-MM-DDTHH:mm:ss.SSSZ，精确到毫秒，UTC时区，即，如1970-01-01T00:00:00.000Z
  update_time
    string    资源栈实例的更新时间，格式为YYYY-MM-DDTHH:mm:ss.SSSZ，精确到毫秒，UTC时区，即，如1970-01-01T00:00:00.000Z
  var_overrides.vars_uri_content
    string    vars_uri对应的文件内容
  var_overrides.vars_body
    string    HCL参数文件的内容。HCL模板支持参数传入，即，同一个模板可以给予不同的参数而达到不同的效果
    
    * vars_body使用HCL的tfvars格式，用户可以将“.tfvars”中的内容提交到vars_body中
    
    * 资源编排服务支持vars_body和vars_uri，如果以上两种方式中声明了同一个变量，将报错400
    
    * 如果vars_body过大，可以使用vars_uri
    
    * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储对应的vars_body
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-05-15T15:39:25.210Z",
  "latest_stack_set_operation_id": "3fef5d3e-27b6-44e8-9769-1d7262bd9430",
  "region": "cn-north-7",
  "stack_domain_id": "6cbcca2a2f114a63841bdbc7a19b7b09",
  "stack_id": "ea6a4f0e-ee8a-494e-b12a-8be4a1e65af2",
  "stack_name": "my_hello_world_stack",
  "stack_set_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
  "stack_set_name": "my_hello_world_stack_set",
  "status": "OPERATION_COMPLETE",
  "update_time": "2023-05-15T16:39:25.210Z",
  "var_overrides": {
    "vars_body": "var_key1=\"var_value1\"",
    "vars_uri_content": "var_key2=\"var_value2\""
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
