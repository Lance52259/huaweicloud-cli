# UpdateSinkTaskQuota

修改转储任务的配额。

2022年9月前创建的实例支持调用此接口新增转储任务配额，2022年9月及以后创建的实例，转储任务配额默认为最大值，由于转储任务配额不支持减少，调用此接口修改转储任务配额会报错。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    实例转储ID。
    
    请参考[查询实例](ShowInstance.xml)返回的数据。
  --sink_max_tasks
    required    integer    body    转储任务的总个数。
```

## 请求示例

```bash
hcloud Kafka UpdateSinkTaskQuota --cli-profile=profileName --project_id=value --connector_id=value --sink_max_tasks=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
