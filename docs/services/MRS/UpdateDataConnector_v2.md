# UpdateDataConnector

更新数据连接

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/data-connectors/{{connector_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    数据连接id
  --data_connector.connector_name
    required    string    body    数据连接名称。
  --data_connector.source_info
    required    string    body    数据源信息，为json格式，不同数据连接有不同的信息，各数据源的source_info请求内容可参见示例。
  --data_connector.source_type
    required    string    body    数据连接类型。
    - RDS_POSTGRES：RDS服务PostgreSQL数据库
    - RDS_MYSQL：RDS服务MySQL数据库
    - gaussdb-mysql：云数据库GaussDB(for MySQL)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MRS UpdateDataConnector/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateDataConnector/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_connector": {
      "connector_name": "string",
      "source_info": "{\"db_name\":\"default\",\"user_name\":\"mrs\",\"password\":\"******\",\"rds_instance_id\":\"3aa55f1cb4c3491686936130f21e9f16in01\"}",
      "source_type": "RDS_MYSQL"
    }
  },
  "path": {
    "connector_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS UpdateDataConnector/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    更新映射请求操作结果，succeeded为操作成功，failed为操作失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
