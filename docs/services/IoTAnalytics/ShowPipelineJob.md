# ShowPipelineJob

获取指定管道作业的详情

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/pipelines/{{pipeline_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    管道ID
```

## 请求示例

```bash
hcloud IoTAnalytics ShowPipelineJob --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_config.{*}
    object    管道作业详细配置，每个作业可选择不同的算子进行组合，各算子的使用方法详见：数据管道算子配置指南。
  pipeline_info.pipeline_id
    string    管道ID
  pipeline_info.pipeline_name
    string    管道名称
  pipeline_info.data_source_id
    string    数据源ID
  pipeline_info.data_store_list.[N].data_store_id
    string    存储ID
  pipeline_info.data_store_list.[N].data_store_group_id
    string    存储组ID
  pipeline_info.data_store_list.[N].product_id
    string    产品ID
  pipeline_info.pipeline_description
    string    管道描述
  pipeline_info.tag_list.[N].operator_id
    string    算子Id
  pipeline_info.tag_list.[N].data_store_id
    string    存储ID
  pipeline_info.tag_list.[N].tag
    string    标签信息
  pipeline_info.pipeline_state
    string    管道状态
  pipeline_info.status
    string    操作状态
  pipeline_info.rtu
    integer    运行管道的RTU个数
  pipeline_info.created_time
    string    创建时间
  pipeline_info.modified_time
    string    修改时间
  pipeline_info.user_id
    string    用户ID
  pipeline_info.has_savepoint
    boolean    已停止的管道作业是否有历史缓存数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_config": {
    "definition": {
      "pipelineDescription": "IoTDA产品数据接入管道",
      "pipelineName": "IoTDAPipeline"
    },
    "operatorInstances": [
      {
        "className": "IoTDASource",
        "configs": {
          "basicConfigs": {
            "dataSourceId": "xxx",
            "eventTime": {
              "jsonPath": "body.services[0].event_time",
              "pattern": "yyyyMMdd’T’HHmmss’Z’"
            },
            "name": "xxx"
          }
        },
        "id": "operator1"
      },
      {
        "className": "ProductFilter",
        "configs": {
          "basicConfigs": {
            "appId": "xxx",
            "name": "xxx产品",
            "productId": "xxx"
          }
        },
        "fromOperators": [
          {
            "id": "operator1"
          }
        ],
        "id": "operator2"
      },
      {
        "className": "DataStoreSink",
        "configs": {
          "basicConfigs": {
            "dataStore": {
              "dataStoreGroupId": "xxx",
              "dataStoreId": "xxx",
              "dataStoreName": "xxx",
              "dataStoreProperty": {
                "deviceId": "header.device_id",
                "properties": [
                  {
                    "existingProperty": "body.services[?(@.service_id=='Battery')].properties.batteryLevel",
                    "name": "xxx",
                    "type": "INTEGER"
                  },
                  {
                    "existingProperty": "body.services[?(@.service_id=='Battery')].properties.batteryThreshold",
                    "name": "Battery_batteryThreshold",
                    "type": "INTEGER"
                  }
                ]
              }
            },
            "name": "xx产品的数据输出"
          }
        },
        "fromOperators": [
          {
            "id": "operator2"
          }
        ],
        "id": "operator3"
      }
    ]
  },
  "pipeline_info": {
    "created_time": "string",
    "data_source_id": "string",
    "data_store_list": [
      {
        "data_store_group_id": "string",
        "data_store_id": "string",
        "product_id": "string"
      }
    ],
    "has_savepoint": true,
    "modified_time": "string",
    "pipeline_description": "string",
    "pipeline_id": "string",
    "pipeline_name": "string",
    "pipeline_state": "string",
    "rtu": 0,
    "status": "string",
    "tag_list": [
      {
        "data_store_id": "string",
        "operator_id": "string",
        "tag": "string"
      }
    ],
    "user_id": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
