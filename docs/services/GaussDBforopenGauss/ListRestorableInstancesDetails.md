# ListRestorableInstancesDetails

查询可用于备份恢复的实例列表，实例信息要符合备份条件。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/restorable-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --source_instance_id
    required    string    query    源实例id，需要恢复的实例ID。
  --backup_id
    optional    string    query    实例备份信息ID，根据备份ID查询实例拓扑信息，过滤查询出来的实例，包含节点数，副本数等。参数为空时，根据restore_time查询。。
  --backup_restore_type
    optional    string    query    **参数解释**:
    查备份恢复的粒度。
    **约束限制**:
    不涉及。
    **取值范围**:
      - INSTANCE
      - DATABASE_TABLE
      - DATABASE
    
    **默认取值**:
    INSTANCE
  --instance_name
    optional    string    query    **参数解释**:
    目标实例名称，通过此参数过滤实例列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --restore_time
    optional    string    query    恢复点，当备份ID为空时，通过此参数查询实例拓扑信息，过滤实例列表。
  --source_backup_schema
    optional    string    query    **参数解释**:
    源实例的备份类型。
    **约束限制**:
    不涉及。
    **取值范围**:
      - INSTANCE
      - DATABASE_TABLE
    
    **默认取值**:
    INSTANCE
  --target_instance_id
    optional    string    query    **参数解释**:
    目标实例ID，通过此参数过滤实例列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListRestorableInstancesDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListRestorableInstancesDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_restore_type": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "restore_time": "value",
    "source_backup_schema": "value",
    "source_instance_id": "value",
    "target_instance_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListRestorableInstancesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].instance_name
    string    实例名称。
  instances.[N].instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  instances.[N].volume_type
    string    存储类型。
  instances.[N].data_volume_size
    number    磁盘大小，单位：GB。
  instances.[N].version
    string    实例版本信息。
  instances.[N].mode
    string    部署形态。
  instances.[N].instance_mode
    string    实例模型，企业版，标准版，基础版。
  total_count
    integer    查询出来的实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_list": [
    {
      "data_volume_size": 500,
      "instance_id": "3ea6d6463c9a4baf9a47c5b74464307cin14",
      "instance_mode": "enterprise",
      "instance_name": "gaussdb_hzx",
      "mode": "Ha",
      "version": "V2.0-1.3",
      "volume_type": "ULTRAHIGH"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
