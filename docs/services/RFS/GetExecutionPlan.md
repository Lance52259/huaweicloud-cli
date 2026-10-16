# GetExecutionPlan

获取执行计划（GetExecutionPlan）

此API用于获取指定执行计划的详细内容（即执行计划项目），用户可通过此API得知指定执行计划在执行后，资源栈中的资源会发生何种变化

如果执行计划状态为`CREATION_IN_PROGRESS`或`CREATION_FAILED`，则不返回执行计划项目列表

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/execution-plans/{{execution_plan_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --execution_plan_name
    required    string    path    执行计划的名称。此名字在domain_id+区域+project_id+stack_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --stack_name
    required    string    path    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --execution_plan_id
    optional    string    query    执行计划（execution_plan）的唯一ID。
    
    此ID由资源编排服务在生成执行计划的时候生成，为UUID。
    
    由于执行计划名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的执行计划，删除，再重新创建一个同名执行计划。
    
    对于团队并行开发，用户可能希望确保，当前我操作的执行计划就是我认为的那个，而不是其他队友删除后创建的同名执行计划。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的执行计划所对应的ID都不相同，更新不会影响ID。如果给予的execution_plan_id和当前执行计划的ID不一致，则返回400
  --stack_id
    optional    string    query    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud RFS GetExecutionPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS GetExecutionPlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execution_plan_name": "value",
    "project_id": "value",
    "stack_name": "value"
  },
  "query": {
    "execution_plan_id": "value",
    "stack_id": "value"
  }
}
```

```bash
hcloud RFS GetExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_plan_items.[N]
    array<string>    执行计划项目的列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_plan_items": [
    {
      "action": "ADD",
      "attributes": [
        {
          "name": "cidr",
          "target_value": "172.16.0.0/16"
        },
        {
          "name": "dhcp_enable",
          "target_value": "true"
        },
        {
          "name": "dns_list",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "gateway_ip",
          "target_value": "192.168.128.1"
        },
        {
          "name": "id",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "name",
          "target_value": "subnet_demo"
        },
        {
          "name": "region"
        },
        {
          "name": "site_id",
          "target_value": "mock_site_id"
        },
        {
          "name": "site_info",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "status",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "timeouts"
        },
        {
          "name": "vpc_id",
          "target_value": "mock_vpc_id"
        }
      ],
      "mode": "RESOURCE",
      "provider_name": "huawei.com/provider/huaweicloud",
      "resource_name": "subnet",
      "resource_type": "huaweicloud_iec_vpc_subnet"
    },
    {
      "action": "ADD",
      "attributes": [
        {
          "name": "cidr",
          "target_value": "172.16.0.0/16"
        },
        {
          "name": "description"
        },
        {
          "name": "enterprise_project_id",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "id",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "name",
          "target_value": "test_name"
        },
        {
          "name": "region",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "routes",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "secondary_cidr"
        },
        {
          "name": "status",
          "target_value": "(will be generated after apply)"
        },
        {
          "name": "tags"
        },
        {
          "name": "timeouts"
        }
      ],
      "mode": "RESOURCE",
      "provider_name": "huawei.com/provider/huaweicloud",
      "resource_name": "vpc",
      "resource_type": "huaweicloud_vpc"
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
