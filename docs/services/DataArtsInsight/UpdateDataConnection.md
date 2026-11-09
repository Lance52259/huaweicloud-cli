# UpdateDataConnection

数据源更新

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/connections/{{connection_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --connection_id
    required    string    path    数据源ID
  --database_name
    required    string    body    数据库名
  --name
    required    string    body    数据源名称
  --source
    required    string    body    数据源来源：rds,dws,mrs,gaussdb,public,restapi,dli
  --type
    required    string    body    数据源类型；MYSQL,POSTGRESQL,DWS,OPENGAUSS,DLI,CLICKHOUSE,API,DORIS
  --cluster.id
    optional    string    body    关联云实例ID
  --config.auth_type
    optional    string    body    验证方式；AKSK、TOKEN
  --config.connect_type
    optional    string    body    资源类型（连接方式）default、other
  --config.ds_ak
    optional    string    body    用户ak（验证方式为AKSK时必填）
  --config.ds_project_id
    optional    string    body    DLI队列归属rpojectId
  --config.ds_sk
    optional    string    body    用户sk（验证方式为AKSK时必填）
  --config.protocol
    optional    string    body    协议：REST
  --config.queue_name
    optional    string    body    SQL队列
  --config.region_id
    optional    string    body    DLI归属regionId；当前不支持跨region，值只能是当前regionId
  --config.request_method
    optional    string    body    请求方式：GET、POST
  --config.request_params.[N].alias_name
    optional    string    body    参数别名
  --config.request_params.[N].field_type
    optional    string    body    参数类型 String、Long、Decimal、List<String>、List<Long>、List<Decimal>、DateTime、Bool、PageIndex、PageNum
  --config.request_params.[N].location
    optional    string    body    位置
  --config.request_params.[N].param_name
    optional    string    body    参数名称
  --config.request_params.[N].param_source
    optional    string    body    参数来源 custom、user、userGroup
  --config.request_params.[N].tag_id
    optional    string    body    标签ID，当param_source为user时必填
  --config.request_params.[N].type
    optional    boolean    body    是否加密
  --config.request_params.[N].value.[N]
    optional    array<string>    body    参数值
  --config.request_url
    optional    string    body    API数据源时，请求url
  --config.resp_param.[N].alias_name
    optional    string    body    参数别名
  --config.resp_param.[N].field_type
    optional    string    body    参数类型；String、Long、Decimal、DateTime、Bool
  --config.resp_param.[N].param_name
    optional    string    body    参数名称
  --config.ssl
    optional    boolean    body    ssl参数配置
  --config.time_out
    optional    integer    body    API数据源时，请求超时时间
  --config.token_key
    optional    string    body    token key
  --config.token_value
    optional    string    body    token value
  --description
    optional    string    body    数据源描述信息
  --host
    optional    string    body    域名，非集群数据源必填，如mysql
  --password
    optional    string    body    密码
  --port
    optional    integer    body    端口
  --region_id
    optional    string    body    当前region的ID
  --server_list
    optional    string    body    集群模式（多实例）必填，如DWS，ClickHouse
  --user_name
    optional    string    body    用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight UpdateDataConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight UpdateDataConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster": {
      "id": "e559efe1-9756-483c-a06d-e2d8bf65c54d"
    },
    "config": {
      "auth_type": "NO_AUTH",
      "connect_type": "default/other",
      "ds_ak": "****",
      "ds_project_id": "",
      "ds_sk": "string",
      "protocol": "REST",
      "queue_name": "default",
      "region_id": "cn-north-7",
      "request_method": "GET",
      "request_params": [
        {
          "alias_name": "resourceCode",
          "field_type": "String",
          "location": "Parameter",
          "param_name": "resourceCode",
          "param_source": "custom",
          "tag_id": "value",
          "type": true,
          "value": [
            {}
          ]
        }
      ],
      "request_url": "https://100.85.218.159:20168/v1/170a235024c54f8fa45e81c18d5822df/datasets",
      "resp_param": [
        {
          "alias_name": "pid",
          "field_type": "Long",
          "param_name": "pid"
        }
      ],
      "ssl": true,
      "time_out": 10000,
      "token_key": "",
      "token_value": ""
    },
    "database_name": "gaussdb",
    "description": "",
    "host": "10.63.0.167",
    "name": "dws04",
    "password": "ModernBI@123",
    "port": 8000,
    "region_id": "cn-north-7",
    "server_list": "x.x.x.x:xxxx",
    "source": "dli",
    "type": "DLI",
    "user_name": "modernbi"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight UpdateDataConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "Update Data Connection Success!"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
