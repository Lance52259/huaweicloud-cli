# CreateDataConnector

创建数据连接

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/data-connectors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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

```bash
hcloud MRS CreateDataConnector/v2 --cli-profile=profileName --project_id=value --data_connector.connector_name=value --data_connector.source_info=value --data_connector.source_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  connector_id
    string    数据连接创建成功后系统返回的数据连接ID值。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"{\n    \"connector_id\":\"0822239c1e80d4502f82c008937da9b5\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
