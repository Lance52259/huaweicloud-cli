# ShowPhysicalProcesses

查询物理会话列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/physical-processes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    关联RDS的ID。
  --keyword
    optional    string    query    会话结果筛选关键子，长度最大255
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~128。不传该参数时，默认值为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ShowPhysicalProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowPhysicalProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ShowPhysicalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  physical_processes.[N].id
    integer    会话id
  physical_processes.[N].user
    string    用户
  physical_processes.[N].host
    string    主机
  physical_processes.[N].db
    string    数据库
  physical_processes.[N].state
    string    状态
  physical_processes.[N].command
    string    连接状态，一般是休眠（sleep），查询（query），连接（connect）
  physical_processes.[N].info
    string    线程执行的 sql 语句
  physical_processes.[N].time
    integer    会话持续时间，单位秒
  physical_processes.[N].trx_executed_time
    integer    事务持续时间，单位秒
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "physical_processes": [
    {
      "command": "Sleep",
      "db": "ddm_db_test_0001",
      "hots": "172.16.241.84:58908",
      "id": 1973,
      "info": null,
      "state": "",
      "time": 13977,
      "trx_executed_time": 0,
      "user": "DDMRW1613058863"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
