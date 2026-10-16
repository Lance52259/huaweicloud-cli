# ListMigrationTask

查询迁移任务列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/migration-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量。
  --name
    optional    string    query    迁移任务名称。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

```bash
hcloud DCS ListMigrationTask --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    迁移任务数量。
  migration_tasks.[N].task_id
    string    迁移任务ID。
  migration_tasks.[N].task_name
    string    迁移任务名称。
  migration_tasks.[N].status
    string    迁移任务状态，这个字段的值包括：SUCCESS（成功）, FAILED（失败）, MIGRATING（迁移中），TERMINATED（已结束）。
  migration_tasks.[N].migration_type
    string    迁移任务类型，包括备份文件导入和在线迁移两种类型。
  migration_tasks.[N].migration_method
    string    迁移方式，包括全量迁移和增量迁移两种类型。
  migration_tasks.[N].ecs_tenant_private_ip
    string    迁移机租户侧私有IP，与目的/源redis私有IP处于同VPC，可将此IP加入白名单。
  migration_tasks.[N].data_source
    string    源redis地址，格式为ip:port或者桶名。
  migration_tasks.[N].source_instance_name
    string    源实例名称，若自建redis则为空。
  migration_tasks.[N].source_instance_id
    string    源实例ID，若自建redis则为空。
  migration_tasks.[N].target_instance_addrs
    string    目标redis地址，格式为ip:port。
  migration_tasks.[N].target_instance_name
    string    目标实例名称。
  migration_tasks.[N].target_instance_id
    string    目标实例ID。
  migration_tasks.[N].created_at
    string    迁移任务创建时间。
  migration_tasks.[N].description
    string    迁移任务描述。
  migration_tasks.[N].source_instance_status
    string    源实例状态，若自建redis则为空。
  migration_tasks.[N].target_instance_status
    string    目标实例状态。
  migration_tasks.[N].source_instance_subnet_id
    string    源实例子网ID，若自建redis则为空。
  migration_tasks.[N].target_instance_subnet_id
    string    目标实例子网ID。
  migration_tasks.[N].source_instance_spec_code
    string    源实例规格编码，若自建redis则为空。
  migration_tasks.[N].target_instance_spec_code
    string    目标实例规格编码。
  migration_tasks.[N].error_message
    string    错误信息。
  migration_tasks.[N].released_at
    string    迁移机释放时间。
  migration_tasks.[N].version
    string    版本。
  migration_tasks.[N].resume_mode
    string    操作模式，分为auto和manual。
  migration_tasks.[N].supported_features.[N]
    array<string>    支持的特性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "migration_tasks": [
    {
      "created_at": "2021-06-16T06:12:55.508Z",
      "data_source": "192.168.0.200:6379",
      "description": "dcs-test",
      "error_message": null,
      "migration_method": "incremental_migration",
      "migration_type": "online_migration",
      "released_at": "202404011057",
      "resume_mode": "auto",
      "source_instance_id": "132e0017-715b-4556-930a-95c7db7e8f7a",
      "source_instance_name": "migration-resource",
      "source_instance_spec_code": "redis.single.xu1.tiny.128",
      "source_instance_status": "RUNNING",
      "source_instance_subnet_id": "192.168.0.1",
      "status": "TERMINATED",
      "supported_features": [],
      "target_instance_addrs": "192.168.0.153:6379",
      "target_instance_id": "eb1a8d1c-9ea6-4fcd-ac43-c3d3c2493f06",
      "target_instance_name": "migration-target",
      "target_instance_spec_code": "redis.single.xu1.tiny.128",
      "target_instance_status": "RUNNING",
      "target_instance_subnet_id": "192.168.0.2",
      "task_id": "2944a563-6f27-4604-9c16-a9a53cd95cc7",
      "task_name": "dcs-migration-test-6-16",
      "version": "6.0.21"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
