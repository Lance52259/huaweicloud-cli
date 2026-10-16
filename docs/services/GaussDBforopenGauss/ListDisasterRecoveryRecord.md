# ListDisasterRecoveryRecord

查询容灾操作记录。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/records`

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
  --instance_id
    required    string    path    实例id。
  --entity_id
    required    string    query    实体id（容灾id）
  --entity_type
    required    string    query    实体类型（容灾类型）
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "entity_id": "value",
    "entity_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].id
    string    **参数解释**:
    主键id。
    **取值范围**:
    不涉及。
  records.[N].action
    string    **参数解释**:
    动作。
    **取值范围**:
    不涉及。
  records.[N].status
    string    **参数解释**:
    操作状态。
    **取值范围**:
    不涉及。
  records.[N].message
    string    **参数解释**:
    信息。
    **取值范围**:
    不涉及。
  records.[N].entity_id
    string    **参数解释**:
    实体id。
    **取值范围**:
    不涉及。
  records.[N].entity_type
    string    **参数解释**:
    实体类型。
    **取值范围**:
    不涉及。
  records.[N].job_id
    string    **参数解释**:
    工作流id。
    **取值范围**:
    不涉及。
  records.[N].instance_id
    string    **参数解释**:
    实例id。
    **取值范围**:
    不涉及。
  records.[N].created_at
    string    **参数解释**:
    创建时间。
    **取值范围**:
    不涉及。
  records.[N].updated_at
    string    **参数解释**:
    更新时间。
    **取值范围**:
    不涉及。
  records.[N].extended_info
    object    **参数解释**:
    扩展信息。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": {
    "action": "dr_stream_switchover_to_postcheck",
    "created_at": "2024-07-19T02:00:10Z",
    "entity_id": "643a0dd1-ae7b-47c9-bac4-29590a67b679",
    "entity_type": "dr",
    "extended_info": {},
    "id": "30b74120-4b50-495d-8174-7eeddf7feac5",
    "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
    "job_id": "9fd828a7b2731-48bc-b757-4d26b01027e1",
    "message": "详细信息",
    "status": "success",
    "updated_at": "2024-07-19T02:00:10Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
