# ListDataconnections

查询数据连接列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间id
  --ip
    optional    string    query    数据连接中数据库的ip，支持模糊搜索
  --limit
    optional    string    query    数据条数限制
  --name
    optional    string    query    数据连接名称
  --offset
    optional    string    query    偏移量
  --type
    optional    string    query    数据连接类型,有HIVE,MYSQL,ORALCLE,DWS,HBASE等。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDataconnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDataconnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDataconnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    当前分页返回记录数
  max_records
    integer    返回记录总数，一个工作空间最多只能创建50条数据连接
  total_size
    integer    返回当前空间内创建连接的总数
  data_connection_lists.[N].dw_name
    string    数据连接名称
  data_connection_lists.[N].dw_type
    string    数据连接类型
  data_connection_lists.[N].create_user
    string    数据连接创建者
  data_connection_lists.[N].create_time
    number    数据连接创建时间，时间戳
  data_connection_lists.[N].agent_id
    string    代理id
  data_connection_lists.[N].agent_name
    string    代理名称
  data_connection_lists.[N].dw_id
    string    数据连接id
  data_connection_lists.[N].qualified_name
    string    数据连接限定名称
  data_connection_lists.[N].description
    string    数据连接描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "data_connection_lists": [
    {
      "agent_id": "91f81a12-75c5-43ce-aab8-7149ecef3b17",
      "agent_name": "cdm-4autotest-nodelete",
      "create_time": 1662466707293,
      "create_user": "ei_dayu_y00321344_01",
      "description": null,
      "dw_id": "2356f57300a24cfe85aac643183b9e79",
      "dw_name": "hive444",
      "dw_type": "HIVE",
      "qualified_name": "hive@192.168.0.245-mrs_2x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace-331df7ec60764701a50ba3222d51d874"
    },
    {
      "agent_id": "91f81a12-75c5-43ce-aab8-7149ecef3b17",
      "agent_name": null,
      "create_time": 1662462760052,
      "create_user": "ei_dayu_y00321344_01",
      "description": null,
      "dw_id": "ca978ec842a04089b43c8b1967fcefc2",
      "dw_name": "dws_proxy",
      "dw_type": "DWS",
      "qualified_name": "dws@192.168.0.106-5f05f1f8-4046-4eed-9bbb-2e8dc13caa66.0833a5737480d53b2f25c010dc1a7b88-workspace-331df7ec60764701a50ba3222d51d874"
    }
  ],
  "max_records": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
