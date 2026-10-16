# ListDataConnector

查询数据连接列表

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/data-connectors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --available
    optional    boolean    query    数据连接是否有效
  --connector_id
    optional    string    query    连接id
  --connector_name
    optional    string    query    数据连接名称
  --limit
    optional    integer    query    每页返回的资源个数
  --offset
    optional    integer    query    分页查询起始偏移量
  --source_type
    optional    string    query    数据源类别
```

## 请求示例

1. 执行 `hcloud MRS ListDataConnector/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ListDataConnector/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "available": true,
    "connector_id": "value",
    "connector_name": "value",
    "limit": 1,
    "offset": 1,
    "source_type": "value"
  }
}
```

```bash
hcloud MRS ListDataConnector/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    数据连接总数
  data_connectors.[N]
    array<string>    数据连接详情列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_connectors": [
    {
      "connector_id": "7d169c6c-ab50-4a56-a5d2-240ca20aabda",
      "connector_name": "test",
      "create_by": "148c89d603e048b291f5940935b38f46",
      "create_time": 1681270961,
      "create_user": "xxx",
      "encrypt_type": 2,
      "last_update_by": "148c89d603e048b291f5940935b38f46",
      "last_update_time": 1681270961,
      "source_info": "{\"rds_instance_id\":\"3ce1ae8af8cd43b2bcbd18b7541bb8b0in01\",\"jdbc_url\":\"jdbc:mysql://192.XXX.XXX.XXX:3306/test?socketTimeout=60000\",\"db_name\":\"test\",\"user_name\":\"root\",\"driver_path\":\"mrs-public/dirvers/mysql-connector-java-5.1.47.jar\"}",
      "source_type": "RDS_MYSQL",
      "status": 0,
      "tenant_id": "xxxxe662a7e24cc99bfc858c4558dbf6"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
