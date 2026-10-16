# CreateExecutionPlan

创建执行计划（CreateExecutionPlan）

此API用于在指定的资源栈下生成一个执行计划，执行计划描述了当前资源栈中记录的资源状态和模板描述的目的资源状态之间的区别（如，资源A将以以下配置文件生成，资源B将以下参数从XXX修改成YYY）

调用此API触发创建执行计划之后，可以通过GetExecutionPlanMetadata来跟踪执行计划的状态
当执行计划状态为`AVAILABLE`时，可以通过GetExecutionPlan获取本次执行计划的结果

执行计划不会做过多深层的检查和校验，如用户是否有权限生成、修改资源等

**注意：**
  * 创建执行计划时，指定的资源栈必须存在。如果指定的资源栈不存在，则返回404，用户可通过调用创建资源栈（CreateStack）API来创建资源栈。
  * 如果请求中不含有template_body和template_uri，则返回400
  * 如果资源栈进行了某次部署操作，则在该次部署操作前生成的执行计划将全部失效
  * 执行计划只代表生成时刻的结果，如果执行计划生成后，用户手动修改资源状态，则执行计划不会自动更新
  * 如果资源栈状态处于`DEPLOYMENT_IN_PROGRESS`、`ROLLBACK_IN_PROGRESS`、`DELETION_IN_PROGRESS`等状态时，则不允许创建执行计划，并返回403

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/stacks/{{stack_name}}/execution-plans`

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
  --execution_plan_name
    required    string    body    执行计划的名称。此名字在domain_id+区域+project_id+stack_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --description
    optional    string    body    执行计划的描述。可用于客户识别自己的执行计划。
  --stack_id
    optional    string    body    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
  --template_body
    optional    string    body    HCL模板，描述了资源的目标状态。资源编排服务将比较此模板与当前远程资源的状态之间的区别。
    
    template_body和template_uri 必须有且只有一个存在
    
    **注意：**
      * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储对应的template_body
  --template_uri
    optional    string    body    HCL模板的OBS地址，该模板描述了资源的目标状态。资源编排服务将比较此模板与当前远程资源的状态之间的区别
    
    请确保OBS地址所在局点与使用RFS服务局点一致。
    
    对应的文件应该是纯tf文件或zip压缩包
    
    纯tf文件需要以“.tf”或者“.tf.json”结尾，并遵守HCL语法，且文件的编码格式须为UTF-8
    
    压缩包目前只支持zip格式，文件需要以".zip"结尾。解压后的文件不得包含".tfvars"文件。解压前最大支持1MB，解压后最大支持1MB。zip压缩包文件数量不能超过100个
    
    template_body和template_uri 必须有且只有一个存在
    
    **注意：**
      * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储template_uri对应的模板文件内容。
      * template_uri对应的模板文件如果为zip类型，则内部的文件或文件夹名称长度不得超过255个字节，最深路径长度不得超过2048字节，zip包大小不得超过1MB
  --vars_body
    optional    string    body    HCL参数文件的内容。HCL模板支持参数传入，即，同一个模板可以给予不同的参数而达到不同的效果。
    
    * vars_body使用HCL的tfvars格式，用户可以将“.tfvars”中的内容提交到vars_body中
    
    * 资源编排服务支持vars_body和vars_uri，如果以上两种方式中声明了同一个变量，将报错400
    
    * 如果vars_body过大，可以使用vars_uri
    
    * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储对应的vars_body。
  --vars_structure.[N].encryption.kms.cipher_text
    optional    string    body    数据加密密钥所对应的密文
  --vars_structure.[N].encryption.kms.id
    optional    string    body    解密时，资源编排服务应该使用的KMS密钥的ID，通常是加密时所使用的密钥ID
  --vars_structure.[N].var_key
    optional    string    body    参数的名字
  --vars_structure.[N].var_value
    optional    string    body    参数的值。
    
    注意，参数需要以字符串形式存在，如果是数字，也需要以字符串形式存在，如'10'。
    
    如果需要支持不同类型，或者复杂结构，请使用vars_uri或vars_body
  --vars_uri
    optional    string    body    HCL参数文件的OBS地址。HCL模板支持参数传入，即，同一个模板可以给予不同的参数而达到不同的效果。
    
    请确保OBS地址所在局点与使用RFS服务局点一致。
    
    * vars_uri需要指向一个OBS的pre-signed URL地址，其他地址暂不支持
    
    * 资源编排服务支持vars_body和vars_uri，如果以上两种方式中声明了同一个变量，将报错400
    
    * vars_uri中的内容使用HCL的tfvars格式，用户可以将“.tfvars”中的内容保存到文件并上传到OBS中，并将OBS pre-signed URL传递给vars_uri
    
    * 资源栈集不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储vars_uri对应的参数文件内容
```

## 请求示例

1. 执行 `hcloud AOS CreateExecutionPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS CreateExecutionPlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "execution_plan_name": "value",
    "stack_id": "value",
    "template_body": "value",
    "template_uri": "value",
    "vars_body": "value",
    "vars_structure": [
      {
        "encryption": {
          "kms": {
            "cipher_text": "value",
            "id": "value"
          }
        },
        "var_key": "value",
        "var_value": "value"
      }
    ],
    "vars_uri": "value"
  },
  "path": {
    "project_id": "value",
    "stack_name": "value"
  }
}
```

```bash
hcloud AOS CreateExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  execution_plan_id
    string    执行计划（execution_plan）的唯一ID。
    
    此Id由资源编排服务在生成执行计划的时候生成，为UUID。
    
    由于执行计划名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的执行计划，删除，再重新创建一个同名执行计划。
    
    对于团队并行开发，用户可能希望确保，当前我操作的执行计划就是我认为的那个，而不是其他队友删除后创建的同名执行计划。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的执行计划所对应的ID都不相同，更新不会影响ID。如果给予的execution_plan_id和当前执行计划的ID不一致，则返回400
    
    **注意：**
    * 创建执行计划后，资源编排服务持久化请求并立即返回，客户端不等待请求最终处理完成，用户无法实时感知请求处理结果
    * 资源编排服务最终会将异步部署请求排队，在服务端空闲的情况下逐个处理。用户最大等待时长为1小时
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "execution_plan_id": "fb5e781e-a27d-46e2-9954-242753857a9f"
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
### 错误响应示例（HTTP 409）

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
