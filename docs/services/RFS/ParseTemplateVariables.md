# ParseTemplateVariables

解析模板参数（ParseTemplateVariables）

此API用于解析用户输入的模板中的参数（variable），将解析模板中的所有variable块并返回

* 如果用户传入的模板中定义了variable参数，则返回200和所有variable
* 如果用户传入的模板中没有定义variable参数，则返回200和空对象
* 如果用户请求非法或传入的模板非法，则返回400

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/template-analyses/variables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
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
```

## 请求示例

```bash
hcloud RFS ParseTemplateVariables --cli-profile=profileName --project_id=value --Client-Request-Id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  variables.[N].name
    string    参数的名字
    
    以HCL格式的模板为例，name 为 `my_hello_world_variable`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，name 为 `my_hello_world_variable`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].type
    string    参数的类型
    
    以HCL格式的模板为例，type 为 `string`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，type 为 `string`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].description
    string    参数的描述
    
    以HCL格式的模板为例，description 为 `this is a variable`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，description 为 `this is a variable`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].default
    object    参数默认值。此返回值的类型将与type保持一致
    
    例如，对于type为string的变量，此值的返回类型为string；对于type为number的变量，此值的返回类型为number
    
    以HCL格式的模板为例，default 为 `hello world`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，default 为 `hello world`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].sensitive
    boolean    参数是否为敏感字段
    
    如果variable中没有定义sensitive，默认返回false。
    
    以HCL格式的模板为例，sensitive 为 `false`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，sensitive 为 `false`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].nullable
    boolean    参数是否可设置为null。
    
    如果variable中没有定义nullable，默认返回true。
    
    以HCL格式的模板为例，nullable 为 `false`
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    以json格式的模板为例，nullable 为 `false`
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].validations.[N].condition
    string    校验表达式
  variables.[N].validations.[N].error_message
    string    校验失败后的错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "variables": [
    {
      "default": "my_default_vpc",
      "name": "name",
      "nullable": true,
      "sensitive": true,
      "type": "string",
      "validations": [
        {
          "condition": "${length(var.id) \u003e 2 \u0026\u0026 substr(var.id, 0, 2) == \"my\"}",
          "error_message": "The id value must be a valid id, starting with my."
        }
      ]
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
