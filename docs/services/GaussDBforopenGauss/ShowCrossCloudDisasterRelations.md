# ShowCrossCloudDisasterRelations

查询容灾关系列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.5/{{project_id}}/disaster-recovery/relations`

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
  --dr_role
    optional    string    query    容灾角色 - master 主 - disaster 备
  --dr_status
    optional    string    query    状态 - normal - failover - pending - pre_check_failed - pre_checking
  --dr_type
    optional    string    query    容灾类型 - stream - dorado
  --instance_id
    optional    string    query    实例id，可查询过滤本端实例id。
  --instance_name
    optional    string    query    实例名称，可查询过滤本端实例名称。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dr_role": "value",
    "dr_status": "value",
    "dr_type": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  relations.[N].disaster_type
    string    容灾类型。
  relations.[N].name
    string    容灾任务名称。
  relations.[N].disaster_role
    string    容灾角色。
  relations.[N].created
    string    创建时间，格式为“yyyy-mm-dd hh:mm:ss”。
  relations.[N].updated
    string    更新时间，格式为“yyyy-mm-dd hh:mm:ss”。
  relations.[N].slave_region_instance_info.instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  relations.[N].slave_region_instance_info.project_id
    string    实例项目id。
  relations.[N].slave_region_instance_info.project_name
    string    实例项目名称。
  relations.[N].slave_region_instance_info.region_code
    string    regionCode编码。
  relations.[N].slave_region_instance_info.ip_address
    string    数据ip地址列表“,”分割。
  relations.[N].master_region_instance_info.instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  relations.[N].master_region_instance_info.project_id
    string    实例项目id。
  relations.[N].master_region_instance_info.project_name
    string    实例项目名称。
  relations.[N].master_region_instance_info.region_code
    string    regionCode编码。
  relations.[N].master_region_instance_info.ip_address
    string    数据ip地址列表“,”分割。
  relations.[N].id
    string    容灾记录id。
  relations.[N].synchronization_id
    string    容灾关系唯一id。
  relations.[N].instance_id
    string    当前region实例id。
  relations.[N].instance_name
    string    当前region实例名称。
  relations.[N].instance_status
    string    当前region实例状态。
  relations.[N].status
    string    容灾记录状态。
  relations.[N].precheck_failed_reason
    string    预校验失败原因。
  relations.[N].actions.[N]
    array<string>    实例当前操作action。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "relations": [
    {
      "action": [
        "STREAM_DISASTER_RELATION_MASTER_TAG"
      ],
      "created": "2022-06-16 09:39:51",
      "disaster_role": "disaster",
      "disaster_type": "stream",
      "id": "30b74120-4b50-495d-8174-7eeddf7feac5",
      "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
      "instance_name": "hly-0609-02",
      "master_region_instance_info": {
        "instance_id": "54d4b9fb131745fcba32cb90a05cabb8in14",
        "ip_address": "172.167.1.86,172.167.0.89,172.167.1.229",
        "project_id": "4a52a8a8f63d4c6d966dff0e20b69738",
        "project_name": "sa-fb-1_GaussDB",
        "region_code": "sa-fb-1"
      },
      "name": "DR-task-0962",
      "precheck_failed_reason": "",
      "slave_region_instance_info": {
        "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
        "ip_address": "172.166.1.192,172.166.0.6,172.166.1.135",
        "project_id": "4a52a8a8f63d4c6d966dff0e20b69738",
        "project_name": "sa-fb-1_GaussDB",
        "region_code": "sa-fb-1"
      },
      "status": "normal",
      "synchronization_id": "9446f822-ccd2-43dc-929c-0b78ba7fdf64",
      "updated": "2022-06-16 09:44:55"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
