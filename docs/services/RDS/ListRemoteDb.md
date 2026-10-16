# ListRemoteDb

查询远程SQL Server数据库列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replication/remote-databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --login_user_name
    required    string    body    登录名。
  --login_user_password
    required    string    body    登录密码。要求密码长度在5~64位之间。
  --server_ip
    required    string    body    服务器ip。
  --server_port
    required    string    body    端口号。
  --limit
    optional    integer    body    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    body    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud RDS ListRemoteDb --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListRemoteDb --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "login_user_name": "value",
    "login_user_password": "value",
    "offset": 1,
    "server_ip": "value",
    "server_port": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListRemoteDb --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "character_set": "Chinese_PRC_CI_AS",
      "is_system": true,
      "name": "master",
      "state": "running"
    },
    {
      "character_set": "Chinese_PRC_CI_AS",
      "is_system": true,
      "name": "msdb",
      "state": "running"
    },
    {
      "character_set": "Chinese_PRC_CI_AS",
      "is_system": true,
      "name": "model",
      "state": "running"
    },
    {
      "character_set": "Chinese_PRC_CI_AS",
      "is_system": true,
      "name": "tempdb",
      "state": "running"
    },
    {
      "character_set": "Chinese_PRC_CI_AS",
      "is_system": false,
      "name": "test_db",
      "state": "running"
    }
  ],
  "total_count": 6
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
