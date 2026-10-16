# StopMigrationTask

停止数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration-task/{{task_id}}/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud DCS StopMigrationTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    迁移任务ID。
  task_name
    string    迁移任务名称。
  description
    string    迁移任务描述。
  status
    string    迁移任务状态，这个字段的值包括：SUCCESS, FAILED, MIGRATING，TERMINATED。
  migration_type
    string    迁移任务类型,包括备份文件导入和在线迁移两种类型。
  migration_method
    string    迁移方式，包括全量迁移和增量迁移两种类型。
  ecs_tenant_private_ip
    string    迁移机租户侧私有IP，与目的/源redis私有IP处于同VPC，可将此IP加入白名单
  backup_files.file_source
    string    数据来源，当前仅支持OBS桶方式，取值为：self_build_obs。
  backup_files.bucket_name
    string    OBS桶名。
  backup_files.files.[N].file_name
    string    备份文件名。
  backup_files.files.[N].size
    string    文件大小（单位：Byte）。
  backup_files.files.[N].update_at
    string    文件最后修改时间（格式YYYY-MM-DD HH:MM:SS）。
  backup_files.backup_id
    string    备份记录ID，数据来源为备份记录时必须填写
  network_type
    string    网络类型，包括vpc和vpn两种类型。
  source_instance.addrs
    string    Redis实例名称(source_instance信息中填写)。
  source_instance.password
    string    Redis密码，如果设置了密码，则必须填写。
  source_instance.task_status
    string    任务状态。
  source_instance.id
    string    Redis实例ID。
  source_instance.ip
    string    Redis IP地址。
  source_instance.port
    string    Redis端口。
  source_instance.name
    string    Redis名称。
  source_instance.proxy_multi_db
    boolean    proxy实例是否开启了多DB。
  source_instance.db
    string    Redis数据库。
  target_instance.id
    string    Redis实例ID（target_instance信息中必须填写）。
  target_instance.name
    string    Redis实例名称(target_instance信息中填写)。
  target_instance.password
    string    Redis密码，如果设置了密码，则必须填写。
  target_instance.task_status
    string    任务状态。
  target_instance.ip
    string    Redis IP地址。
  target_instance.port
    string    Redis端口。
  target_instance.addrs
    string    Redis实例地址。
  target_instance.proxy_multi_db
    boolean    proxy实例是否开启了多DB。
  target_instance.db
    string    Redis数据库。
  created_at
    string    迁移任务创建时间。
  updated_at
    string    迁移任务完成时间。
  released_at
    string    迁移机释放时间。
  version
    string    版本。
  resume_mode
    string    操作模式，分为auto和manual。
  supported_features.[N]
    array<string>    支持的特性。
  tenant_vpc_id
    string    租户VPC ID。
  tenant_subnet_id
    string    租户子网ID。
  tenant_security_group_id
    string    租户安全组ID。
  bandwidth_limit_mb
    string    带宽限制速度。
  task_status
    string    任务状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2019/10/22 14:44:30",
  "migration_type": "incremental_migration",
  "network_type": "vpc",
  "source_instance": {
    "addrs": "192.168.1.2:6379",
    "db": "0",
    "id": "86157b69-8a62-47f9-8c55-fa6ddc8927e1",
    "ip": "192.168.1.2",
    "name": "dcs-test",
    "password": "DCStest123",
    "port": "6379",
    "proxy_multi_db": false,
    "task_status": "RUNNING"
  },
  "status": "TERMINATING",
  "target_instance": {
    "addrs": "192.168.1.2:6379",
    "db": "0",
    "id": "86157b69-8a62-47f9-8c55-fa6ddc8927ee",
    "ip": "192.168.1.2",
    "name": "test-instance",
    "password": "DCStest123",
    "port": "6379",
    "proxy_multi_db": false,
    "task_status": "RUNNING"
  },
  "task_id": "a276c1ffa0a54c2597fc824b917db317",
  "task_name": "migration1",
  "updated_at": "2019/10/22 18:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
