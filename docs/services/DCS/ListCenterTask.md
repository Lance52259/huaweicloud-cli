# ListCenterTask

查询任务中心任务列表

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    查询结束时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20230612155959。
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --start_time
    optional    string    query    查询开始时间，时间为UTC时间。格式：yyyyMMddHHmmss，如：20200609160000。
```

## 请求示例

1. 执行 `hcloud DCS ListCenterTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListCenterTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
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
hcloud DCS ListCenterTask --cli-profile=profileName --cli-jsonInput=request.json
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
    
    EXTEND：变更规格
    
    BindEip：开启公网访问
    
    UnBindEip：关闭公网访问
    
    AddReplica：添加副本
    
    DelReplica：删除副本
    
    AddWhitelist：设置IP白名单
    
    UpdatePort：修改端口
    
    RemoveIpFromDns：域名摘除IP
    
    masterStandbySwapJob: 主备切换任务
    
    modify：修改密码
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
  tasks.[N].error_code
    string    错误代码
  tasks.[N].enable_show
    boolean    是否有详细任务进展，可以展开查看
  tasks.[N].job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_count": 2,
  "tasks": [
    {
      "created_at": "2023-06-17T08:18:06.597Z",
      "details": {
        "new_cache_mode": "single",
        "new_capacity": 0.25,
        "old_cache_mode": "single",
        "old_capacity": 0.125
      },
      "enable_show": true,
      "error_code": "111400063",
      "id": "8abf6e1e72c12e7c0172c15b508500aa",
      "job_id": "8abf6e1e87bce0740187bd32748b0530",
      "name": "ChangeInstanceSpec",
      "status": "SUCCESS",
      "updated_at": "2023-06-17T08:18:10.106Z",
      "user_id": "d53977d1adfb49c5b025ba7d33a13fd7",
      "user_name": "paas_dcs_a00421997_02"
    },
    {
      "created_at": "2023-06-17T08:18:06.597Z",
      "details": null,
      "enable_show": true,
      "error_code": "111400063",
      "id": "ff80808188bfde180188c36bb9ca4a30",
      "job_id": "ff80808188bfde180188c36bb9c44a2f",
      "name": "dcsExportJob",
      "status": "SUCCESS",
      "updated_at": "2023-06-17T08:18:10.106Z",
      "user_id": "bb259bd2b8b644a1b4a573a20318af51",
      "user_name": "paas_dcs_a00421997_01"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
