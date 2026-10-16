# ShowPrivateModuleVersionMetadata

获取私有模块版本元数据（ShowPrivateModuleVersionMetadata）

获取当前私有模块对应的版本的元数据信息

  * 具体返回的信息见ShowPrivateModuleVersionMetadataResponseBody。
  * 如果module_name和module_id同时存在，则资源编排服务会检查是否两个匹配，如果不匹配则会返回400。

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`GET /v1/private-modules/{{module_name}}/versions/{{module_version}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --module_name
    required    string    path    私有模块（private-module）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --module_version
    required    string    path    模块的版本号。版本号遵循语义化版本号（Semantic Version），为用户自定义
  --module_id
    optional    string    query    私有模块（private-module）的唯一Id。
    
    此Id由资源编排服务在生成模块的时候生成，为UUID。
    
    由于私有模块名称仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的私有模块，删除，再重新创建一个同名私有模块。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有模块就是我认为的那个，而不是其他队友删除后创建的同名私有模块。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有模块所对应的Id都不相同，更新不会影响Id。如果给予的module_id和当前模块的Id不一致，则返回400
```

## 请求示例

1. 执行 `hcloud AOS ShowPrivateModuleVersionMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS ShowPrivateModuleVersionMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "module_name": "value",
    "module_version": "value"
  },
  "query": {
    "module_id": "value"
  }
}
```

```bash
hcloud AOS ShowPrivateModuleVersionMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  module_name
    string    私有模块（private-module）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  module_id
    string    私有模块（private-module）的唯一Id。
    
    此Id由资源编排服务在生成模块的时候生成，为UUID。
    
    由于私有模块名仅在同一时间下唯一，即允许用户先生成一个叫HelloWorld的私有模块，删除，再重新创建一个同名私有模块。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有模块就是我以为的那个，而不是其他队友删除后创建的同名私有模块。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有模块所对应的Id都不相同，更新不会影响Id。如果给予的module_id和当前模块的Id不一致，则返回400
  module_version
    string    模块的版本号。版本号必须遵循语义化版本号（Semantic Version），为用户自定义
  version_description
    string    模块版本（module version）的描述。可用于客户识别并管理模块的版本。注意：模块版本为不可更新（immutable），即描述不可更新，如果需要更新，请删除后重建
  create_time
    string    私有模块（private-module）版本的生成时间，格式为YYYY-MM-DDTHH:mm:ss.SSSZ，精确到毫秒，UTC时区，即，如1970-01-01T00:00:00.000Z。
  module_source
    string    在模板中使用模块需要定义如下格式：
      module "my_hello_word_module" {
        source = {module_source}
      }
    
    其中{module_source}为本参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2024-12-11T08:03:37.417Z",
  "module_id": "fd0e12bc-a1a4-4cac-8cbe-b023c389736b",
  "module_name": "test-limit_vpc_resource-module20241211160209172862",
  "module_source": "rf://rfs.{region}.myhuaweicloud.com/private/1e05315aa3ec47b18db03f3771bbb4f3/test-limit_vpc_resource-module20241211160209172862?version=1.0.0",
  "module_version": "1.0.0",
  "version_description": "My First Hello World Module Version Description"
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
