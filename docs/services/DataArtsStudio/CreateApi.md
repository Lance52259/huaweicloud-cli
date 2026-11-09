# CreateApi

创建API。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/apis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --api_type
    optional    string    body    -
  --auth_type
    optional    string    body    -
  --backend_config.backend_paras.[N].backend_para_name
    optional    string    body    对应的后端参数
  --backend_config.backend_paras.[N].name
    optional    string    body    api请求参数名称
  --backend_config.backend_paras.[N].position
    optional    string    body    参数位置
  --backend_config.constant_paras.[N].description
    optional    string    body    常量参数描述
  --backend_config.constant_paras.[N].name
    optional    string    body    常量参数名
  --backend_config.constant_paras.[N].position
    optional    string    body    常量参数位置
  --backend_config.constant_paras.[N].type
    optional    string    body    常量参数类型
  --backend_config.constant_paras.[N].value
    optional    string    body    常量参数值
  --backend_config.host
    optional    string    body    后端host
  --backend_config.path
    optional    string    body    后端请求Path
  --backend_config.protocol
    optional    string    body    后端请求协议类型
  --backend_config.timeout
    optional    integer    body    后端超时时间
  --backend_config.type
    optional    string    body    后端请求类型
  --body
    optional    string    body    请求体内容描述，仅注册类API使用。
  --catalog_id
    optional    string    body    目录ID
  --data_mask_paras.[N].algorithm_name
    optional    string    body    算法名称。
  --data_mask_paras.[N].algorithm_parameters
    optional    string    body    参数。
  --data_mask_paras.[N].algorithm_type
    optional    string    body    算法类型。
  --data_mask_paras.[N].column_name
    optional    string    body    敏感字段。
  --data_mask_paras.[N].en_name
    optional    string    body    算法名称。
  --data_mask_paras.[N].failure_policy
    optional    string    body    -
  --data_mask_switch
    optional    boolean    body    数据脱敏开关。
  --datasource_config.access_mode
    optional    string    body    获取数据的模式
  --datasource_config.access_type
    optional    string    body    取数方式
  --datasource_config.backend_paras.[N].condition
    optional    string    body    操作符
  --datasource_config.backend_paras.[N].mapping
    optional    string    body    映射字段
  --datasource_config.backend_paras.[N].name
    optional    string    body    参数名称
  --datasource_config.connection_id
    optional    string    body    数据连接ID
  --datasource_config.connection_name
    optional    string    body    数据连接名称
  --datasource_config.database
    optional    string    body    数据库名
  --datasource_config.datatable
    optional    string    body    数据表名称
  --datasource_config.order_paras.[N].description
    optional    string    body    排序参数描述信息。
  --datasource_config.order_paras.[N].field
    optional    string    body    对应的参数字段
  --datasource_config.order_paras.[N].name
    optional    string    body    排序参数名称
  --datasource_config.order_paras.[N].optional
    optional    boolean    body    是否可选
  --datasource_config.order_paras.[N].order
    optional    integer    body    排序参数顺序
  --datasource_config.order_paras.[N].sort
    optional    string    body    排序方式
  --datasource_config.pagination
    optional    string    body    -
  --datasource_config.queue
    optional    string    body    DLI的队列名称
  --datasource_config.response_paras.[N].description
    optional    string    body    参数描述
  --datasource_config.response_paras.[N].example_value
    optional    string    body    参数示例值
  --datasource_config.response_paras.[N].field
    optional    string    body    绑定的表字段
  --datasource_config.response_paras.[N].name
    optional    string    body    参数名
  --datasource_config.response_paras.[N].type
    optional    string    body    参数类型
  --datasource_config.sql
    optional    string    body    脚本模式下的sql语句
  --datasource_config.table_id
    optional    string    body    数据表ID
  --datasource_config.total_size_sql
    optional    string    body    总条数计算脚本SQL。
  --datasource_config.type
    optional    string    body    数据源的类型
  --datasource_config_list.[N].access_mode
    optional    string    body    获取数据的模式
  --datasource_config_list.[N].access_type
    optional    string    body    取数方式
  --datasource_config_list.[N].backend_paras.[N].condition
    optional    string    body    操作符
  --datasource_config_list.[N].backend_paras.[N].mapping
    optional    string    body    映射字段
  --datasource_config_list.[N].backend_paras.[N].name
    optional    string    body    参数名称
  --datasource_config_list.[N].connection_id
    optional    string    body    数据连接ID
  --datasource_config_list.[N].connection_name
    optional    string    body    数据连接名称
  --datasource_config_list.[N].database
    optional    string    body    数据库名
  --datasource_config_list.[N].datatable
    optional    string    body    数据表名称
  --datasource_config_list.[N].order_paras.[N].description
    optional    string    body    排序参数描述信息。
  --datasource_config_list.[N].order_paras.[N].field
    optional    string    body    对应的参数字段
  --datasource_config_list.[N].order_paras.[N].name
    optional    string    body    排序参数名称
  --datasource_config_list.[N].order_paras.[N].optional
    optional    boolean    body    是否可选
  --datasource_config_list.[N].order_paras.[N].order
    optional    integer    body    排序参数顺序
  --datasource_config_list.[N].order_paras.[N].sort
    optional    string    body    排序方式
  --datasource_config_list.[N].pagination
    optional    string    body    -
  --datasource_config_list.[N].queue
    optional    string    body    DLI的队列名称
  --datasource_config_list.[N].response_paras.[N].description
    optional    string    body    参数描述
  --datasource_config_list.[N].response_paras.[N].example_value
    optional    string    body    参数示例值
  --datasource_config_list.[N].response_paras.[N].field
    optional    string    body    绑定的表字段
  --datasource_config_list.[N].response_paras.[N].name
    optional    string    body    参数名
  --datasource_config_list.[N].response_paras.[N].type
    optional    string    body    参数类型
  --datasource_config_list.[N].sql
    optional    string    body    脚本模式下的sql语句
  --datasource_config_list.[N].table_id
    optional    string    body    数据表ID
  --datasource_config_list.[N].total_size_sql
    optional    string    body    总条数计算脚本SQL。
  --datasource_config_list.[N].type
    optional    string    body    数据源的类型
  --description
    optional    string    body    api 描述
  --groovy_content
    optional    string    body    Groovy文本，仅Groovy类API使用。
  --log_flag
    optional    boolean    body    是否启用访问日志
  --manager
    optional    string    body    API审核人。
  --name
    optional    string    body    api 名称
  --path
    optional    string    body    API路径。
  --protocol
    optional    string    body    -
  --publish_type
    optional    string    body    -
  --request_paras.[N].default_value
    optional    string    body    默认值
  --request_paras.[N].description
    optional    string    body    参数的描述
  --request_paras.[N].example_value
    optional    string    body    实例值
  --request_paras.[N].name
    optional    string    body    参数名
  --request_paras.[N].necessary
    optional    boolean    body    参数是否必填
  --request_paras.[N].position
    optional    string    body    参数的位置
  --request_paras.[N].support_null
    optional    boolean    body    支持NULL值。
  --request_paras.[N].type
    optional    string    body    参数的类型
  --request_type
    optional    string    body    -
  --retention_period
    optional    integer    body    最低保留期限，单位小时。
  --tags.[N]
    optional    array<string>    body    标签。
  --visibility
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateApi --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_type": "API_SPECIFIC_TYPE_CONFIGURATION",
    "auth_type": "APP",
    "backend_config": {
      "backend_paras": [
        {
          "backend_para_name": "string",
          "name": "string",
          "position": "REQUEST_PARAMETER_POSITION_PATH"
        }
      ],
      "constant_paras": [
        {
          "description": "string",
          "name": "string",
          "position": "REQUEST_PARAMETER_POSITION_PATH",
          "type": "REQUEST_PARAMETER_TYPE_NUMBER",
          "value": "string"
        }
      ],
      "host": "string",
      "path": "string",
      "protocol": "PROTOCOL_TYPE_HTTP",
      "timeout": 0,
      "type": "REQUEST_TYPE_POST"
    },
    "body": "string",
    "catalog_id": "string",
    "data_mask_paras": [
      {
        "algorithm_name": "string",
        "algorithm_parameters": "string",
        "algorithm_type": "string",
        "column_name": "string",
        "en_name": "string",
        "failure_policy": "SKIP"
      }
    ],
    "data_mask_switch": true,
    "datasource_config": {
      "access_mode": "SQL",
      "access_type": "SCRIPT",
      "backend_paras": [
        {
          "condition": "CONDITION_TYPE_EQ",
          "mapping": "string",
          "name": "string"
        }
      ],
      "connection_id": "string",
      "connection_name": "string",
      "database": "string",
      "datatable": "string",
      "order_paras": [
        {
          "description": "string",
          "field": "string",
          "name": "string",
          "optional": true,
          "order": 0,
          "sort": "ASC"
        }
      ],
      "pagination": "DEFAULT",
      "queue": "string",
      "response_paras": [
        {
          "description": "string",
          "example_value": "string",
          "field": "string",
          "name": "string",
          "type": "REQUEST_PARAMETER_TYPE_NUMBER"
        }
      ],
      "sql": "string",
      "table_id": "string",
      "total_size_sql": "string",
      "type": "MYSQL"
    },
    "datasource_config_list": [
      {
        "access_mode": "SQL",
        "access_type": "SCRIPT",
        "backend_paras": [
          {
            "condition": "CONDITION_TYPE_EQ",
            "mapping": "string",
            "name": "string"
          }
        ],
        "connection_id": "string",
        "connection_name": "string",
        "database": "string",
        "datatable": "string",
        "order_paras": [
          {
            "description": "string",
            "field": "string",
            "name": "string",
            "optional": true,
            "order": 0,
            "sort": "ASC"
          }
        ],
        "pagination": "DEFAULT",
        "queue": "string",
        "response_paras": [
          {
            "description": "string",
            "example_value": "string",
            "field": "string",
            "name": "string",
            "type": "REQUEST_PARAMETER_TYPE_NUMBER"
          }
        ],
        "sql": "string",
        "table_id": "string",
        "total_size_sql": "string",
        "type": "MYSQL"
      }
    ],
    "description": "string",
    "groovy_content": "string",
    "log_flag": true,
    "manager": "string",
    "name": "string",
    "path": "string",
    "protocol": "PROTOCOL_TYPE_HTTP",
    "publish_type": "PUBLISH_TYPE_PUBLIC",
    "request_paras": [
      {
        "default_value": "string",
        "description": "string",
        "example_value": "string",
        "name": "string",
        "necessary": true,
        "position": "REQUEST_PARAMETER_POSITION_PATH",
        "support_null": true,
        "type": "REQUEST_PARAMETER_TYPE_NUMBER"
      }
    ],
    "request_type": "REQUEST_TYPE_POST",
    "retention_period": 0,
    "tags": [
      {}
    ],
    "visibility": "WORKSPACE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建成功的API ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "6b9e682fd6d0ef7c0f67470124b20762"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
