# ShowQueues

队列列表，展示10条数据，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/entities/queue`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowQueues --cli-profile=profileName --project_id=value --instance=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<object>    队列信息列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "charging_mode": 0,
      "create_time": 1553168198000,
      "cu_count": 0,
      "default_hetu_engine_version": "2.1.0",
      "default_spark_version": "3.3.1",
      "description": "System queue for default, query on demand",
      "owner": "DLI",
      "queue_id": 0,
      "queue_name": "default",
      "queue_type": "sql",
      "resource_mode": 0,
      "support_hetu_engine_versions": [
        "2.1.0"
      ],
      "support_spark_versions": [
        "3.3.1"
      ]
    },
    {
      "charging_mode": 1,
      "create_time": 1731584646976,
      "cu_count": 16,
      "cu_spec": 16,
      "default_spark_version": "2.4.5",
      "description": "",
      "engine": "spark",
      "enterprise_project_id": "0",
      "feature": "",
      "is_restarting": false,
      "is_support_multiple_spark_driver": true,
      "labels": "",
      "max_cu_count": 16,
      "owner": "username",
      "platform": "x86_64",
      "queue_id": 95674,
      "queue_name": "dlg_query",
      "queue_resource_type": "container",
      "queue_type": "sql",
      "resource_id": "ff1f7a5c-1085-49de-8e52-501291f696a6",
      "resource_mode": 0,
      "support_spark_versions": [
        "2.4.5"
      ],
      "used_cu": 4
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
