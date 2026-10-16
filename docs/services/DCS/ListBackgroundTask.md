# ListBackgroundTask

查询后台任务列表

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --end_time
    optional    string    query    查询结束时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20200617155959。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --start_time
    optional    string    query    查询开始时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20200609160000。
```

## 请求示例

1. 执行 `hcloud DCS ListBackgroundTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListBackgroundTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud DCS ListBackgroundTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_count
    string    任务个数
  tasks.[N].id
    string    后台任务ID
  tasks.[N].name
    string    后台任务名，目前支持以下取值：
    
    ChangeInstanceSpec：变更规格
    
    BindEip：开启公网访问
    
    UnBindEip：关闭公网访问
    
    AddReplica：添加副本
    
    DelReplica：删除副本
    
    AddWhitelist：设置IP白名单
    
    UpdatePort：修改端口
    
    RemoveIpFromDns：域名摘除IP
  tasks.[N].details.old_capacity
    string    变更前的容量，仅在变更规格时有值。
  tasks.[N].details.new_capacity
    string    变更后的容量，仅在变更规格时有值。
  tasks.[N].details.enable_public_ip
    boolean    是否开启公网访问，仅在开启公网访问时有值。
  tasks.[N].details.public_ip_id
    string    公网IP的ID，仅在开启公网访问时有值。
  tasks.[N].details.public_ip_address
    string    公网IP地址，仅在开启公网访问时有值。
  tasks.[N].details.enable_ssl
    boolean    是否开启SSL，仅在开启SSL时有值。
  tasks.[N].details.old_cache_mode
    string    变更前的缓存类型，仅在变更规格时有值。
  tasks.[N].details.new_cache_mode
    string    变更后的缓存类型，仅在变更规格时有值。
  tasks.[N].details.old_resource_spec_code
    string    变更前的规格参数，仅在变更规格时有值。
  tasks.[N].details.new_resource_spec_code
    string    变更后的规格参数，仅在变更规格时有值。
  tasks.[N].details.old_replica_num
    integer    变更前的副本数量，仅在变更规格时有值。
  tasks.[N].details.new_replica_num
    integer    变更后的副本数量，仅在变更规格时有值。
  tasks.[N].details.old_cache_type
    string    变更前的缓存类型，仅在变更规格时有值。
  tasks.[N].details.new_cache_type
    string    变更后的规格类型，仅在变更规格时有值。
  tasks.[N].details.replica_ip
    string    副本IP。
  tasks.[N].details.replica_az
    string    副本所在可用区。
  tasks.[N].details.group_name
    string    组名。
  tasks.[N].details.old_port
    integer    旧端口。
  tasks.[N].details.new_port
    integer    新端口。
  tasks.[N].details.is_only_adjust_charging
    boolean    是否只是调整计费模式。
  tasks.[N].details.account_name
    string    账号名称。
  tasks.[N].details.source_ip
    string    源IP。
  tasks.[N].details.target_ip
    string    目标IP。
  tasks.[N].details.node_name
    string    节点信息。
  tasks.[N].details.rename_commands.[N]
    array<string>    重命名的指令。
  tasks.[N].details.updated_config_length
    integer    更新配置项的长度。
  tasks.[N].user_name
    string    用户名
  tasks.[N].user_id
    string    用户ID
  tasks.[N].params
    string    任务相关参数
  tasks.[N].status
    string    任务状态
  tasks.[N].created_at
    string    任务启动时间，格式为2020-06-17T07:38:42.503Z
  tasks.[N].updated_at
    string    任务结束时间，格式为2020-06-17T07:38:42.503Z
  tasks.[N].enable_show
    boolean    是否有详细任务进展，可以展开查看
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_count": 1,
  "tasks": [
    {
      "created_at": "2020-06-17T08:18:06.597Z",
      "details": {
        "account_name": "account1",
        "group_name": "group1",
        "is_only_adjust_charging": false,
        "new_cache_mode": "single",
        "new_cache_type": "single",
        "new_capacity": "0.25",
        "new_port": 6379,
        "new_replica_num": 1,
        "new_resource_spec_code": "redis.single.xu1.tiny.256",
        "node_name": "node1",
        "old_cache_mode": "single",
        "old_cache_type": "single",
        "old_capacity": "0.125",
        "old_port": 6379,
        "old_replica_num": 1,
        "old_resource_spec_code": "redis.single.xu1.tiny.125",
        "rename_commands": [],
        "replica_az": "az01",
        "replica_ip": "192.192.0.1",
        "source_ip": "192.192.0.0",
        "target_ip": "192.192.0.1",
        "updated_config_length": 0
      },
      "enable_show": false,
      "id": "8abf6e1e72c12e7c0172c15b508500aa",
      "name": "EXTEND",
      "status": "SUCCESS",
      "updated_at": "2020-06-17T08:18:10.106Z",
      "user_id": "d53977d1adfb49c5b025ba7d33a13fd7",
      "user_name": "dcs_000_02"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
