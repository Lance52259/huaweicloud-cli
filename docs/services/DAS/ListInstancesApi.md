# ListInstancesApi

获取实例列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/get-instance-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cur_page
    optional    integer    body    页数
  --engine_type
    optional    string    body    数据库引擎类型
  --engine_version
    optional    string    body    实例版本
  --instance_status
    optional    string    body    实例状态
  --instance_type
    optional    string    body    实例类型
  --page_size
    optional    integer    body    页大小
  --transaction_flag
    optional    boolean    body    历史事务是否开启
```

## 请求示例

1. 执行 `hcloud DAS ListInstancesApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListInstancesApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cur_page": 1,
    "engine_type": "value",
    "engine_version": "value",
    "instance_status": "value",
    "instance_type": "value",
    "page_size": 1,
    "transaction_flag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListInstancesApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_infos.[N].instance_id
    string    实例ID
  instance_infos.[N].instance_name
    string    实例名称
  instance_infos.[N].instance_status
    string    实例状态
  instance_infos.[N].version
    string    实例版本号
  instance_infos.[N].engine_type
    string    引擎类型
  instance_infos.[N].ip
    string    客户端IP
  instance_infos.[N].port
    integer    客户端端口号
  instance_infos.[N].cpu
    integer    实例cpu核数
  instance_infos.[N].mem
    integer    实例内存大小
  instance_infos.[N].login_flag
    boolean    实例登录是否启用
  instance_infos.[N].slow_sql_flag
    boolean    慢sql是否启用
  instance_infos.[N].dead_lock_flag
    boolean    死锁分析是否启用
  instance_infos.[N].lock_blocking_flag
    boolean    锁阻塞是否启用
  instance_infos.[N].charge_flag
    boolean    当前实例是否计费
  instance_infos.[N].instance_type
    string    实例类型
  instance_infos.[N].full_sql_flag
    boolean    全量sql是否启用
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_infos": [
    {
      "charge_flag": true,
      "cpu": 0,
      "dead_lock_flag": true,
      "engine_type": "string",
      "full_sql_flag": true,
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "instance_type": "string",
      "ip": "string",
      "lock_blocking_flag": true,
      "login_flag": true,
      "mem": 0,
      "port": 0,
      "slow_sql_flag": true,
      "version": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
