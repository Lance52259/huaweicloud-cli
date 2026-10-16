# ShowAgentInfos

该接口用于查询执行过安装UniAgent任务的主机列表信息。

- 云服务：AOM（AOM）
- 接口版本：v4
- 请求方式：`POST /v1/uniagent-console/agent-list/all`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id_list.[N]
    optional    array<string>    body    agent ID列表信息。
  --coc_cmdb_id_list.[N]
    optional    array<string>    body    cmdb  ID列表信息。
  --ecs_id_list.[N]
    optional    array<string>    body    ecs ID列表信息。
  --page
    optional    integer    body    分页查询的起始页数（第几页）。默认值：1。
  --page_size
    optional    integer    body    每页查询数量，默认20。
```

## 请求示例

1. 执行 `hcloud AOM ShowAgentInfos/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ShowAgentInfos/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "coc_cmdb_id_list": [
      {}
    ],
    "ecs_id_list": [
      {}
    ],
    "page": 1,
    "page_size": 1
  }
}
```

```bash
hcloud AOM ShowAgentInfos/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page
    integer    页码，默认1
  page_size
    integer    每页数量，默认20
  total_count
    integer    总数量
  data_list.[N].inner_ip
    string    机器 IP。
  data_list.[N].import_ip
    string    机器导入IP。
  data_list.[N].agent_id
    string    agent id。
  data_list.[N].host_name
    string    主机名。
  data_list.[N].os_type
    string    操作系统。
  data_list.[N].agent_state
    string    UniAgent状态。
  data_list.[N].project_id
    string    所属project ID。
  data_list.[N].version
    string    UniAgent版本。
  data_list.[N].is_hw_cloud_host
    string    是否华为云机器。
  data_list.[N].vpc_id
    string    VPC ID。
  data_list.[N].cmdb_id
    string    CMDB ID.
  data_list.[N].ecs_id
    string    ECS ID。唯一值.
  data_list.[N].domain_id
    string    机器所属domain ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxxxxx",
      "agent_state": "ONLINE",
      "cmdb_id": 123456,
      "domain_id": 123456,
      "ecs_id": 123456,
      "host_name": "test0222",
      "import_ip": "1.2.3.4",
      "inner_ip": "1.2.3.4",
      "is_hw_cloud_host": false,
      "os_type": "LINUX",
      "project_id": 1234565,
      "version": "1.0.0",
      "vpc_id": null
    }
  ],
  "page": 1,
  "page_size": 1,
  "total_count": 20
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.32000003",
  "error_msg": "Invalid parameter."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.32000002",
  "error_msg": "No permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
