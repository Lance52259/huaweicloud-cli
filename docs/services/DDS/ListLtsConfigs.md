# ListLtsConfigs

查询LTS日志配置信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询记录数。取值范围：0~50。不传该参数时，默认查询前50条实例的云服务日志配置信息。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud DDS ListLtsConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_lts_configs.[N].instance.id
    string    实例ID。
  instance_lts_configs.[N].instance.name
    string    实例名字。
  instance_lts_configs.[N].instance.mode
    string    实例类型，对应单节点，副本集，集群三种。
  instance_lts_configs.[N].instance.datastore.type
    string    数据库引擎，值为mongodb。
  instance_lts_configs.[N].instance.datastore.version
    string    数据库大版本。
  instance_lts_configs.[N].instance.status
    string    实例状态。
  instance_lts_configs.[N].instance.enterprise_project_id
    string    实例归属的企业项目ID，如果是default企业项目，值为0，如果是其他企业项目，请参考企业项目相关内容。
  instance_lts_configs.[N].instance.actions.[N]
    array<string>    实例正在执行的动作。
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    LTS日志类型，不能为空，具有以下日志类型。
    - audit_log
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    云日志服务LTS日志组ID。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    云日志服务LTS日志流ID。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    是否上传。
  total_count
    integer    全部可查询的云服务日志配置结果个数，等于所有DDS实例的个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "OPS_AUDIT_LOG"
        ],
        "datastore": {
          "type": "mongodb",
          "version": 4
        },
        "enterprise_project_id": "0",
        "id": "520c58ba00a3497e97ce0b9604874dd6in02",
        "mode": "Single",
        "name": "dds-1f84",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "audit_log",
          "lts_group_id": "ec6dc499-1a63-4229-a0c2-a2afa8bcfc95",
          "lts_stream_id": "cae69d2e-378b-41dd-b3c9-3ca1cd5335bc"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
