# PauseResumeDataSynchronization

该接口用于暂停/恢复具备容灾关系的实例数据同步。

该接口需要对具备容灾关系的两个实例分别各调用一次，2次接口都调用成功才能成功暂停/恢复容灾实例数据同步。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/data-synchronization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --action
    required    string    body    指定容灾实例数据同步操作。
    取值pause，表示暂停容灾实例的数据同步。
    取值resume，表示恢复容灾实例的数据同步。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL PauseResumeDataSynchronization --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    暂停/恢复具备容灾关系的实例数据同步的工作ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "58b7579a-efea-3713-887c-4694234cbdc3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
