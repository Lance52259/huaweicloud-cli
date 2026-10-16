# CreatePrivateModule

创建私有模块（CreatePrivateModule）

创建一个空的私有模块。如果用户给予了module_version与module_uri，则在创建私有模块的同时，在私有模块下创建一个私有模块版本。
  * 模块允许用户将可复用的代码编辑在一起供模块使用。
  * 如果同名私有模块在当前账户中已经存在，则会返回失败。
  * 版本号遵循语义化版本号（Semantic Version），为用户自定义。
  * 资源编排服务只会对模块进行浅校验，如文件大小、是否可以解压、文件数量等。并不会深度校验，即不会做语法类校验。

以HCL格式的模板为例，模板中引用私有模块的语法如下：
```
module "my_hello_word_module" {
  source = "rf://rfs.{region_id}.myhuaweicloud.com/private/{domain_id}/{module_name}?version=={module_version}"
}
```

以JSON格式的模板为例，模板中引用私有模块的语法如下：
```
{
  "module": {
    "my_hello_word_module": {
      "source": "rf://rfs.{region_id}.myhuaweicloud.com/private/{domain_id}/{module_name}?version=={module_version}"
    }
  }
}
```
对应上述两个例子中的模块链接（source字段的内容）可以调用ShowPrivateModuleVersionMetadata返回的module_source字段中获取

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`POST /v1/private-modules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --module_name
    required    string    body    私有模块（private-module）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --module_description
    optional    string    body    私有模块（private-module）的描述。可用于客户识别被管理的私有模块。如果想要更新私有模块的描述，可以通过UpdatePrivateModuleMetadata API。
  --module_uri
    optional    string    body    模块（module）包的OBS地址。模块允许用户将可复用的代码编辑在一起供模块使用。
    
    OBS地址支持同类型Region之间进行互相访问（Region分为通用Region和专属Region，通用Region指面向公共租户提供通用云服务的Region；专属Region指只承载同一类业务或只面向特定租户提供业务服务的专用Region）
    
    模块包只支持zip压缩包，文件需要以".zip"结尾。关于模块包的校验要求如下：
      * 模块包中不得包含以".tfvars"结尾的文件
      * 模块包解压前后的大小均应控制在1MB以内
      * 模块包内的文件数量不能超过100个
      * 模块包内的文件路径不允许以正斜线（/）开头
      * 模块包内的文件路径分隔符之间不允许为空格、"."和".."
      * 模块包内的文件路径最长为2048
      * 模块包内的文件名最长为255
      * 模块包内应至少有一份模板文件（以".tf"或".tf.json"结尾的文件）
    
    **注意：**
      * 模块中的内容不支持敏感数据加密，资源编排服务会直接明文使用、log、展示、存储module_uri对应的模块包。
  --module_version
    optional    string    body    模块的版本号。版本号必须遵循语义化版本号（Semantic Version），为用户自定义
  --version_description
    optional    string    body    模块版本（module version）的描述。可用于客户识别并管理模块的版本。注意：模块版本为不可更新（immutable），即描述不可更新，如果需要更新，请删除后重建
```

## 请求示例

1. 执行 `hcloud AOS CreatePrivateModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS CreatePrivateModule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "module_description": "value",
    "module_name": "value",
    "module_uri": "value",
    "module_version": "value",
    "version_description": "value"
  }
}
```

```bash
hcloud AOS CreatePrivateModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  module_id
    string    私有模块（private-module）的唯一Id。
    
    此Id由资源编排服务在生成模块的时候生成，为UUID。
    
    由于私有模块名仅在同一时间下唯一，即允许用户先生成一个叫HelloWorld的私有模块，删除，再重新创建一个同名私有模块。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有模块就是我以为的那个，而不是其他队友删除后创建的同名私有模块。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有模块所对应的Id都不相同，更新不会影响Id。如果给予的module_id和当前模块的Id不一致，则返回400
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "module_id": "fd0e12bc-a1a4-4cac-8cbe-b023c389736b"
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
