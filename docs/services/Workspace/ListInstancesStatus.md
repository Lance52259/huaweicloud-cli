# ListInstancesStatus

该接口用于查询桌面登录状态。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connections/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ListInstancesStatus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statics.[N].static_name
    string    统计对象名称(虚拟机组名称、桌面组名称)。
  statics.[N].running_num
    integer    运行数目(运行中、启动中、故障迁移中、迁移中)。
  statics.[N].stop_num
    integer    关机数目(关机中、已关机)。
  statics.[N].hibernate_num
    integer    休眠数目(休眠中、已休眠)。
  statics.[N].other_num
    integer    其他(未知、删除失败、删除中)。
  statics.[N].attached_num
    integer    已分配数目。
  statics.[N].unattached_num
    integer    未分配数目。
  statics.[N].cannot_attach_num
    integer    不可分配数目(分配失败、解分配失败、解分配成功)。
  statics.[N].in_process_num
    integer    处理中(分配中、解分配中)。
  statics.[N].in_use_num
    integer    使用中数目。
  statics.[N].unregistered_num
    integer    未注册数目。
  statics.[N].ready_num
    integer    空闲数目。
  statics.[N].disconnected_num
    integer    断开连接数目。
  statics.[N].unknown_num
    integer    未知数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statics": [
    {
      "attached_num": 2147483647,
      "cannot_attach_num": 2147483647,
      "disconnected_num": 2147483647,
      "hibernate_num": 2147483647,
      "in_process_num": 2147483647,
      "in_use_num": 2147483647,
      "other_num": 2147483647,
      "ready_num": 2147483647,
      "running_num": 2147483647,
      "static_name": "string",
      "stop_num": 2147483647,
      "unattached_num": 2147483647,
      "unknown_num": 2147483647,
      "unregistered_num": 2147483647
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
