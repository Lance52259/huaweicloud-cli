# GetStackMetadata

获取资源栈元数据（GetStackMetadata）

此API用于获取指定资源栈的元数据，包括资源栈ID、资源栈名称、资源栈描述、创建时间、更新时间、资源栈状态、委托授权等信息。

具体信息见GetStackMetadataResponseBody。

注：
当资源栈状态处于非终态（即以`IN_PROGRESS`结尾，详细见下方）状态时，资源栈的元数据信息处于转变阶段，可能为部署前的状态，也可能为部署后的状态。
只有当资源栈状态处于终态（即以`COMPLETE`或`FAILED`结尾，详细见下方）时，资源栈的元数据信息才是部署后的状态

非终态状态包括但不限于以下状态：
  * 正在部署（DEPLOYMENT_IN_PROGRESS）
  * 正在回滚（ROLLBACK_IN_PROGRESS）
  * 正在删除（DELETION_IN_PROGRESS）

终态状态包括但不限于以下状态：
  * 生成空资源栈完成（CREATION_COMPLETE）
  * 部署失败（DEPLOYMENT_FAILED）
  * 部署完成（DEPLOYMENT_COMPLETE）
  * 回滚失败（ROLLBACK_FAILED）
  * 回滚完成（ROLLBACK_COMPLETE）
  * 删除失败（DELETION_FAILED）

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/metadata`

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
  --stack_id
    optional    string    query    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
```

## 请求示例

```bash
hcloud RFS GetStackMetadata --cli-profile=profileName --project_id=value --Client-Request-Id=value --stack_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack_id
    string    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
  stack_name
    string    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  description
    string    资源栈的描述。可用于客户识别自己的资源栈。
  vars_structure.[N].var_key
    string    参数的名字
  vars_structure.[N].var_value
    string    参数的值。
    
    注意，参数需要以字符串形式存在，如果是数字，也需要以字符串形式存在，如'10'。
    
    如果需要支持不同类型，或者复杂结构，请使用vars_uri或vars_body
  vars_structure.[N].encryption.kms.id
    string    解密时，资源编排服务应该使用的KMS密钥的ID，通常是加密时所使用的密钥ID
  vars_structure.[N].encryption.kms.cipher_text
    string    数据加密密钥所对应的密文
  vars_body
    string    HCL参数文件的内容。HCL模板支持参数传入，即，同一个模板可以给予不同的参数而达到不同的效果。
    
    * vars_body使用HCL的tfvars格式，用户可以将“.tfvars”中的内容提交到vars_body中
    
    * 资源编排服务支持vars_body和vars_uri，如果以上两种方式中声明了同一个变量，将报错400
    
    * 如果vars_body过大，可以使用vars_uri
    
    * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储对应的vars_body。
  enable_deletion_protection
    boolean    删除保护的标识位，如果不传默认为false，即默认不开启资源栈删除保护（删除保护开启后资源栈不允许被删除）
    
    在UpdateStack API中，如果该参数未在RequestBody中给予，则不会对资源栈的删除保护属性进行更新
  enable_auto_rollback
    boolean    自动回滚的标识位，如果不传默认为false，即默认不开启资源栈自动回滚（自动回滚开启后，如果部署失败，则会自动回滚，并返回上一个稳定状态）
    
    在UpdateStack API中，如果该参数未在RequestBody中给予，则不会对资源栈的自动回滚属性进行更新
    该属性与使用模板导入资源功能互斥，如果资源栈的自动回滚设置为true，则不允许部署包含导入资源的模板
  status
    string    资源栈的状态
    * `CREATION_COMPLETE` - 生成空资源栈完成，并没有任何部署
    * `DEPLOYMENT_IN_PROGRESS` - 正在部署，请等待
    * `DEPLOYMENT_FAILED` - 部署失败。请从status_message获取错误信息汇总，或者调用ListStackEvents获得事件详情
    * `DEPLOYMENT_COMPLETE` - 部署完成
    * `ROLLBACK_IN_PROGRESS` - 部署失败，正在回滚，请等待
    * `ROLLBACK_FAILED` - 回滚失败。请从status_message获取错误信息汇总，或者调用ListStackEvents获得事件详情
    * `ROLLBACK_COMPLETE` - 回滚完成
    * `DELETION_IN_PROGRESS` - 正在删除，请等待
    * `DELETION_FAILED` - 删除失败。请从status_message获取错误信息汇总，或者调用ListStackEvents获得事件详情
  agencies.[N].provider_name
    string    用户使用的provider的名字。如果用户给予的provider_name含有重复的值，则返回400
  agencies.[N].agency_name
    string    对应provider所使用的IAM委托名称，资源编排服务会使用此委托的权限去访问、创建对应provider的资源。agency_name和agency_urn必须有且只有一个存在
  agencies.[N].agency_urn
    string    委托URN
    
    当用户定义Agency时，agency_name和agency_urn 必须有且只有一个存在。
    
    推荐用户在使用信任委托时给予agency_urn。
  status_message
    string    当资源栈的状态为任意失败状态（即以 `FAILED` 结尾时），将会展示简要的错误信息总结以供debug
  vars_uri_content
    string    vars_uri对应的文件内容
  create_time
    string    资源栈的生成时间
    格式遵循RFC3339，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z
  update_time
    string    资源栈的更新时间（更新场景包括元数据更新场景和部署场景）
    格式遵循RFC3339，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "agency_name": "rf_admin_trust",
      "provider_name": "huaweicloud"
    }
  ],
  "create_time": "2023-03-16T03:28:20Z",
  "description": "my hello world stack",
  "enable_auto_rollback": false,
  "enable_deletion_protection": false,
  "stack_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
  "stack_name": "my_hello_world_stack",
  "status": "DEPLOYMENT_COMPLETE",
  "update_time": "2023-05-24T08:56:10Z"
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
