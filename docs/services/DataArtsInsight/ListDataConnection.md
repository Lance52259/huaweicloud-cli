# ListDataConnection

获取数据源列表

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --all
    optional    boolean    query    是否返回全部数据源列表
  --limit
    optional    integer    query    返回最大条数
  --name
    optional    string    query    数据源名称过滤
  --offset
    optional    integer    query    偏移量
  --sort_dir
    optional    string    query    排序类型；ASC,DESC
  --sort_key
    optional    string    query    排序字段；支持name,creation_date,update_date
  --type
    optional    string    query    数据源类型 MYSQL,POSTGRESQL,DWS,OPENGAUSS,DLI,CLICKHOUSE,API,DORIS
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ListDataConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListDataConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsInsight ListDataConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_data.[N].id
    string    数据源ID
  page_data.[N].name
    string    数据源名称
  page_data.[N].description
    string    数据源描述
  page_data.[N].host
    string    数据源ip或域名
  page_data.[N].port
    integer    端口
  page_data.[N].server_list
    string    服务列表
  page_data.[N].database_name
    string    数据库名称
  page_data.[N].user_name
    string    用户名
  page_data.[N].url
    string    jdbc连接utl
  page_data.[N].test_url
    string    jdbc连接test_utl
  page_data.[N].password
    string    连接数据库密码
  page_data.[N].source_instance_id
    string    关联云实例id
  page_data.[N].vpc_connection_id
    string    关联云实例vpc_connection_id
  page_data.[N].project_id
    string    项目ID
  page_data.[N].domain_id
    string    用户domainId
  page_data.[N].region_id
    string    所属regionID
  page_data.[N].work_space_id
    string    所属工作空间ID
  page_data.[N].extra
    string    网络配置信息
  page_data.[N].config.ssl
    boolean    ssl参数配置
  page_data.[N].config.region_id
    string    DLI归属regionId；当前不支持跨region，值只能是当前regionId
  page_data.[N].config.connect_type
    string    资源类型（连接方式）default、other
  page_data.[N].config.ds_project_id
    string    DLI队列归属rpojectId
  page_data.[N].config.queue_name
    string    SQL队列
  page_data.[N].config.auth_type
    string    验证方式；AKSK、TOKEN
  page_data.[N].config.ds_ak
    string    用户ak（验证方式为AKSK时必填）
  page_data.[N].config.ds_sk
    string    用户sk（验证方式为AKSK时必填）
  page_data.[N].config.time_out
    integer    API数据源时，请求超时时间
  page_data.[N].config.protocol
    string    协议：REST
  page_data.[N].config.token_key
    string    token key
  page_data.[N].config.token_value
    string    token value
  page_data.[N].config.resp_param.[N].select
    boolean    是否选中
  page_data.[N].config.resp_param.[N].json_path
    string    json路径
  page_data.[N].config.resp_param.[N].alias_name
    string    参数别名
  page_data.[N].config.resp_param.[N].field_type
    string    参数类型；String、Long、Decimal、DateTime、Bool
  page_data.[N].config.resp_param.[N].param_name
    string    参数名称
  page_data.[N].config.param_example
    string    API数据源 参数示例
  page_data.[N].config.request_url
    string    API数据源时，请求url
  page_data.[N].config.request_method
    string    请求方式：GET、POST
  page_data.[N].config.request_params.[N].location
    string    位置
  page_data.[N].config.request_params.[N].value.[N]
    array<string>    参数值
  page_data.[N].config.request_params.[N].tag_id
    string    标签ID，当param_source为user时必填
  page_data.[N].config.request_params.[N].param_name
    string    参数名称
  page_data.[N].config.request_params.[N].alias_name
    string    参数别名
  page_data.[N].config.request_params.[N].field_type
    string    参数类型 String、Long、Decimal、List<String>、List<Long>、List<Decimal>、DateTime、Bool、PageIndex、PageNum
  page_data.[N].config.request_params.[N].param_source
    string    参数来源 custom、user、userGroup
  page_data.[N].config.request_params.[N].type
    boolean    是否加密
  page_data.[N].type
    string    数据源类型；MYSQL,POSTGRESQL,DWS,OPENGAUSS,DLI,CLICKHOUSE,API,DORIS
  page_data.[N].source
    string    数据源来源；rds,dws,mrs,gaussdb,public,restapi,dli
  page_data.[N].mode
    string    模式
  page_data.[N].default_schema
    string    默认schema
  count
    integer    数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "ssl": true
  },
  "creation_date": 1700114987113,
  "creation_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "creation_user_name": "ei_dlv_l00456193_01",
  "database_name": "gaussdb",
  "default_schema": "public",
  "domain_id": "d22f8acf3c90428fb22606b64dc76823",
  "extra": "[{\"ip\": \"100.93.1.17\", \"port\": 8000, \"channelType\": \"eip\"}]",
  "host": "100.93.1.17",
  "id": "a84dff73796649a185b012a96b48f376",
  "mode": "multi-node",
  "name": "dws04_gaussdbtest",
  "port": 8000,
  "project_id": "9c3043ab4dac4055888643b331a0b227",
  "server_list": "100.93.1.17:8000",
  "source": "public",
  "test_url": "jdbc:gaussdb://100.93.1.17:8000/gaussdb?socketTimeout=120\u0026loginTimeout=5\u0026ssl=true",
  "type": "DWS",
  "update_date": 1701071948929,
  "update_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "update_user_name": "ei_dlv_l00456193_01",
  "user_name": "modernbi",
  "work_space_id": "80472a5ea0764ffa850664804b965893"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
