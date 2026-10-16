# NovaListServerActions

查询弹性云服务器的所有历史操作，显示操作行为列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/os-instance-actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaListServerActions --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceActions.[N].action
    string    行为动作
    
    取值范围：
    
    create , delete , evacuate , restore , stop , start , reboot , rebuild , revertResize , confirmResize , detach_volume , attach_volume , attach_interface , detach_interface , lock , unlock , resize , migrate , pause , unpause , suspend , resume , rescue , unrescue , changePassword , shelve ,unshelve , live-migration , live_migration_cancel , live_migration_force_complete , trigger_crash_dump, extend_volume
  instanceActions.[N].instance_uuid
    string    弹性云服务器ID。
  instanceActions.[N].message
    string    行为完成状态信息。
  instanceActions.[N].project_id
    string    项目ID。
  instanceActions.[N].request_id
    string    请求ID。
  instanceActions.[N].start_time
    string    行为开始时间。
  instanceActions.[N].user_id
    string    用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceActions": [
    {
      "action": "resize",
      "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
      "message": "Error",
      "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
      "request_id": "req-ee56c2b5-d33b-4749-ae83-09281dbbb716",
      "start_time": "2014-12-16T10:58:14.000000",
      "user_id": "752be40780484291a9cc7ae50fff3e6d"
    },
    {
      "action": "resize",
      "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
      "message": "Error",
      "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
      "request_id": "req-23cfd57f-c58a-45cd-86a6-eab3e38f3753",
      "start_time": "2014-12-16T10:57:56.000000",
      "user_id": "752be40780484291a9cc7ae50fff3e6d"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
