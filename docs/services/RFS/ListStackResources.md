# ListStackResources

列举资源栈资源（ListStackResources）

此API用于列举资源栈中当前管理的所有资源的信息

当资源栈处于非终态时，仅输出资源栈下资源的简要信息，包含逻辑资源名称（logical_resource_name），逻辑资源类型（logical_resource_type），物理资源id（physical_resource_id），物理资源名称（physical_resource_name），资源状态（status）等信息；当资源栈处于终态时，将额外输出具体信息，如资源属性（resource_attributes）

非终态包括但不限于以下状态：
  * 正在部署（DEPLOYMENT_IN_PROGRESS）
  * 正在删除（DELETION_IN_PROGRESS）
  * 正在回滚（ROLLBACK_IN_PROGRESS）

支持分页返回。如果响应中存在next_marker，则表示实际总输出比当前响应中包含的输出多。在对请求的后续调用中，在请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/resources`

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

1. 执行 `hcloud RFS ListStackResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ListStackResources --skeleton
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
hcloud RFS ListStackResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stack_resources.[N].physical_resource_id
    string    资源的物理id，由该资源的provider、云服务或其他服务提供方在资源部署的时候生成
    
    注：与physical相关的参数可以在模板以外的地方，作为该资源的一种标识
  stack_resources.[N].physical_resource_name
    string    资源的物理名称，由该资源的provider、云服务或其他服务提供方在资源部署的时候定义
    
    注：与physical相关的参数可以在模板以外的地方，作为该资源的一种标识
  stack_resources.[N].logical_resource_name
    string    资源的逻辑名称，由用户在模板中定义
    
    注：与 logical 相关的参数仅仅在模板内部，作为该资源的一种标识
    
    以HCL格式的模板为例，logical_resource_name 为 my_hello_world_vpc
    
    ```hcl
    resource "huaweicloud_vpc" "my_hello_world_vpc" {
      name = "test_vpc"
    }
    ```
    
    以json格式的模板为例，logical_resource_name 为 my_hello_world_vpc
    
    ```json
    {
      "resource": {
        "huaweicloud_vpc": {
          "my_hello_world_vpc": {
            "name": "test_vpc"
          }
        }
      }
    }
    ```
  stack_resources.[N].logical_resource_type
    string    资源的类型
    
    注：与 logical 相关的参数仅仅在模板内部，作为该资源的一种标识
    
    以HCL格式的模板为例，logical_resource_type 为 huaweicloud_vpc
    
    ```hcl
    resource "huaweicloud_vpc" "my_hello_world_vpc" {
      name = "test_vpc"
    }
    ```
    
    以json格式的模板为例，logical_resource_type 为 huaweicloud_vpc
    
    ```json
    {
      "resource": {
        "huaweicloud_vpc": {
          "my_hello_world_vpc": {
            "name": "test_vpc"
          }
        }
      }
    }
    ```
  stack_resources.[N].index_key
    string    资源的索引，如果用户在模板中使用了count或for_each则会返回index_key。如果index_key出现，则logical_resource_name + index_key可以作为该资源的一种标识
    
    如果用户在模板中使用count，则index_key为从0开始的数字
    
    以HCL格式的模板为例，用户在模板中可以通过`huaweicloud_vpc.my_hello_world_vpc[0]`和`huaweicloud_vpc.my_hello_world_vpc[1]`标识两个资源
    
    ```hcl
    resource "huaweicloud_vpc" "my_hello_world_vpc" {
      count = 2
      name = "test_vpc"
    }
    ```
    
    以json格式的模板为例，用户在模板中可以通过`huaweicloud_vpc.my_hello_world_vpc[0]`和`huaweicloud_vpc.my_hello_world_vpc[1]`标识两个资源
    
    ```json
    {
      "resource": {
        "huaweicloud_vpc": {
          "my_hello_world_vpc": {
            "name": "test_vpc",
            "count": 2
          }
        }
      }
    }
    ```
    
    如果用户在模板中使用for_each，则index_key为用户自定义的字符串
    
    以HCL格式的模板为例，用户在模板中可以通过`huaweicloud_vpc.my_hello_world_vpc["vpc1"]`和`huaweicloud_vpc.my_hello_world_vpc["vpc2"]`标识两个资源
    
    ```hcl
    resource "huaweicloud_vpc" "my_hello_world_vpc" {
      for_each = {
        "vpc1" = "test_vpc"
        "vpc2" = "test_vpc"
      }
      name = each.value
    }
    ```
    
    以json格式的模板为例，用户在模板中可以通过`huaweicloud_vpc.my_hello_world_vpc["vpc1"]`和`huaweicloud_vpc.my_hello_world_vpc["vpc2"]`标识两个资源
    
    ```json
    {
      "resource": {
        "huaweicloud_vpc": {
          "my_hello_world_vpc": {
            "for_each": {
              "vpc1": "test_vpc",
              "vpc2": "test_vpc"
            }
            "name": "${each.value}"
          }
        }
      }
    }
    ```
  stack_resources.[N].resource_status
    string    资源的状态
    * `CREATION_IN_PROGRESS` - 正在生成
    * `CREATION_FAILED`      - 生成失败
    * `CREATION_COMPLETE`    - 生成完成
    * `DELETION_IN_PROGRESS` - 正在删除
    * `DELETION_FAILED`      - 删除失败
    * `DELETION_COMPLETE`    - 已经删除
    * `UPDATE_IN_PROGRESS`   - 正在更新。此处的更新特指非替换式更新，如果是替换式更新，则使用CREATION后DELETION
    * `UPDATE_FAILED`        - 更新失败。此处的更新特指非替换式更新，如果是替换式更新，则使用CREATION后DELETION
    * `UPDATE_COMPLETE`      - 更新完成。此处的更新特指非替换式更新，如果是替换式更新，则使用CREATION后DELETION
  stack_resources.[N].status_message
    string    当该资源状态为任意失败状态（即以 `FAILED` 结尾时），将会展示简要的错误信息总结以供debug
  stack_resources.[N].resource_attributes.[N].key
    string    资源属性的键
  stack_resources.[N].resource_attributes.[N].value
    string    资源属性的值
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
    "current_count": 1,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  },
  "stack_resources": [
    {
      "logical_resource_name": "vpc",
      "logical_resource_type": "huaweicloud_vpc",
      "physical_resource_id": "38d617da-9b7f-4550-9ff7-d0e271dd4735",
      "physical_resource_name": "my_vpc",
      "resource_attributes": [
        {
          "key": "cidr",
          "value": "172.16.0.0/16"
        },
        {
          "key": "description",
          "value": ""
        },
        {
          "key": "enterprise_project_id",
          "value": "0"
        },
        {
          "key": "id",
          "value": "38d617da-9b7f-4550-9ff7-d0e271dd4735"
        },
        {
          "key": "name",
          "value": "test_name"
        },
        {
          "key": "region",
          "value": "cn-north-7"
        },
        {
          "key": "routes",
          "value": "[]"
        },
        {
          "key": "secondary_cidr",
          "value": "null"
        },
        {
          "key": "status",
          "value": "OK"
        },
        {
          "key": "tags",
          "value": "null"
        },
        {
          "key": "timeouts",
          "value": "null"
        }
      ],
      "resource_status": "CREATION_COMPLETE"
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
