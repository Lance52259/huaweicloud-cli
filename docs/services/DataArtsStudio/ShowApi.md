# ShowApi

查询API信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/apis/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --api_id
    required    string    path    API ID。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowApi --cli-profile=profileName --project_id=value --workspace=value --api_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    API的ID
  name
    string    API名称
  group_id
    string    API所属分组的ID（共享版）
  description
    string    API 描述
  protocol
    string    API 访问协议
  publish_type
    string    发布类型，公开或者私有
  log_flag
    boolean    是否开启日志记录
  path
    string    API的访问路径
  host
    string    共享版域名
  hosts.instance_id
    string    集群id
  hosts.instance_name
    string    集群名
  hosts.intranet_host
    string    内网地址
  hosts.external_host
    string    外网地址
  hosts.domains.[N]
    array<string>    网关域名
  request_type
    string    API访问方式
  create_user
    string    API创建者
  create_time
    integer    创建时间
  update_time
    integer    更新时间
  manager
    string    API 审核人名称
  status
    string    API的状态（共享版）
  type
    string    API 类型
  debug_status
    string    API调试状态（共享版）
  publish_messages.[N].id
    string    发布编号
  publish_messages.[N].api_id
    string    api编号
  publish_messages.[N].instance_id
    string    集群编号
  publish_messages.[N].instance_name
    string    集群名称
  publish_messages.[N].api_status
    string    api状态
  publish_messages.[N].api_debug
    string    api调试状态
  request_paras.[N].name
    string    参数名
  request_paras.[N].position
    string    参数的位置
  request_paras.[N].type
    string    参数的类型
  request_paras.[N].description
    string    参数的描述
  request_paras.[N].necessary
    boolean    参数是否必填
  request_paras.[N].example_value
    string    实例值
  request_paras.[N].default_value
    string    默认值
  request_paras.[N].support_null
    boolean    支持NULL值。
  datasource_config.type
    string    数据源的类型
  datasource_config.connection_name
    string    数据连接名称
  datasource_config.connection_id
    string    数据连接ID
  datasource_config.database
    string    数据库名
  datasource_config.datatable
    string    数据表名称
  datasource_config.table_id
    string    数据表ID
  datasource_config.queue
    string    DLI的队列名称
  datasource_config.access_type
    string    取数方式
  datasource_config.access_mode
    string    获取数据的模式
  datasource_config.pagination
    string    -
  datasource_config.sql
    string    脚本模式下的sql语句
  datasource_config.backend_paras.[N].name
    string    参数名称
  datasource_config.backend_paras.[N].mapping
    string    映射字段
  datasource_config.backend_paras.[N].condition
    string    操作符
  datasource_config.response_paras.[N].name
    string    参数名
  datasource_config.response_paras.[N].field
    string    绑定的表字段
  datasource_config.response_paras.[N].type
    string    参数类型
  datasource_config.response_paras.[N].description
    string    参数描述
  datasource_config.response_paras.[N].example_value
    string    参数示例值
  datasource_config.order_paras.[N].name
    string    排序参数名称
  datasource_config.order_paras.[N].field
    string    对应的参数字段
  datasource_config.order_paras.[N].optional
    boolean    是否可选
  datasource_config.order_paras.[N].sort
    string    排序方式
  datasource_config.order_paras.[N].order
    integer    排序参数顺序
  datasource_config.order_paras.[N].description
    string    排序参数描述信息。
  datasource_config.total_size_sql
    string    总条数计算脚本SQL。
  backend_config.type
    string    后端请求类型
  backend_config.protocol
    string    后端请求协议类型
  backend_config.host
    string    后端host
  backend_config.timeout
    integer    后端超时时间
  backend_config.path
    string    后端请求Path
  backend_config.backend_paras.[N].name
    string    api请求参数名称
  backend_config.backend_paras.[N].position
    string    参数位置
  backend_config.backend_paras.[N].backend_para_name
    string    对应的后端参数
  backend_config.constant_paras.[N].name
    string    常量参数名
  backend_config.constant_paras.[N].type
    string    常量参数类型
  backend_config.constant_paras.[N].position
    string    常量参数位置
  backend_config.constant_paras.[N].description
    string    常量参数描述
  backend_config.constant_paras.[N].value
    string    常量参数值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backend_config": {
    "backend_paras": [
      {
        "backend_para_name": "d",
        "name": "a",
        "position": "REQUEST_PARAMETER_POSITION_PATH"
      },
      {
        "backend_para_name": "e",
        "name": "b",
        "position": "REQUEST_PARAMETER_POSITION_QUERY"
      },
      {
        "backend_para_name": "f",
        "name": "c",
        "position": "REQUEST_PARAMETER_POSITION_HEADER"
      }
    ],
    "constant_paras": [
      {
        "description": "",
        "name": "g",
        "position": "REQUEST_PARAMETER_POSITION_PATH",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      },
      {
        "description": "",
        "name": "h",
        "position": "REQUEST_PARAMETER_POSITION_QUERY",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      },
      {
        "description": "",
        "name": "j",
        "position": "REQUEST_PARAMETER_POSITION_HEADER",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      }
    ],
    "host": "www.baidu.com",
    "path": "/testApi/{d}/{g}",
    "protocol": "PROTOCOL_TYPE_HTTP",
    "timeout": "100",
    "type": "REQUEST_TYPE_GET"
  },
  "create_time": 1579162215000,
  "datasource_config": null,
  "debug_status": "API_DEBUG_WAITING",
  "description": "",
  "group_id": "677942eeca42b85d82fcef909d8345f4",
  "host": null,
  "hosts": null,
  "id": "6b9e682fd6d0ef7c0f674701adb20762",
  "log_flag": true,
  "manager": "admin",
  "name": "testApi",
  "path": "/testApi/{a}",
  "protocol": "PROTOCOL_TYPE_HTTP",
  "publish_type": "PUBLISH_TYPE_PUBLIC",
  "request_paras": [
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "a",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_PATH",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    },
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "b",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_HEADER",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    },
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "c",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_QUERY",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    }
  ],
  "request_type": "REQUEST_TYPE_POST",
  "status": "API_STATUS_CREATED",
  "type": "API_SPECIFIC_TYPE_CONFIGURATION",
  "update_time": 1579162691000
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
