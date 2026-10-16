# ResizeInstance

实例规格变更。

[**当前通过调用API，只支持按需实例进行实例规格变更。**](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --new_spec_code
    required    string    body    规格变更后的规格ID。
  --new_storage_space
    required    integer    body    规格变更后的消息存储空间，单位：GB。注意：磁盘容量仅支持设置为100的整数倍。
```

## 请求示例

```bash
hcloud RabbitMQ ResizeInstance --cli-profile=profileName --project_id=value --instance_id=value --new_spec_code=value --new_storage_space=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    规格变更任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
