# ListFailedTask

查询绑定、解绑等操作失败的任务信息。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/failed-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量。默认值1000。
  --offset
    optional    integer    query    失败的任务信息列表的偏移量
```

## 请求示例

```bash
hcloud KPS ListFailedTask --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    失败任务总数。
  tasks.[N].task_id
    string    虚拟机ID
  tasks.[N].operate_type
    string    任务的操作类型。
    - FAILED_RESET 重置
    - FAILED_REPLACE 替换
    - FAILED_UNBIND 解绑
  tasks.[N].task_time
    string    任务时间
  tasks.[N].task_error_code
    string    任务失败错误码
  tasks.[N].task_error_msg
    string    任务失败错误码
  tasks.[N].server_name
    string    虚拟机名称
  tasks.[N].server_id
    string    虚拟机ID
  tasks.[N].keypair_name
    string    密钥对名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "keypair_name": "KeyPair-xt",
      "operate_type": "RUNNING_RESET",
      "server_id": "c9aa197b-a6b6-4c33-b3a6-fa0b4ec50006",
      "server_name": "Test",
      "task_error_code": null,
      "task_error_msg": "Update public key error",
      "task_id": "aee8d2fe-5484-4753-9177-5a38dc15546c",
      "task_time": "1523342130000"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
