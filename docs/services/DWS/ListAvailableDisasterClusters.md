# ListAvailableDisasterClusters

该接口用于查询可用的容灾集群列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/disaster-recovery-clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --primary_cluster_id
    required    string    query    **参数解释**：
    主集群ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --standby_az_code
    required    string    query    **参数解释**：
    备集群所在AZ。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --datastore_type
    optional    string    query    **参数解释**：
    数仓类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - dws，dws存算一体。
    - dws3.0，dws存算分离。
    - hybrid，dws实时数仓。
    
    **默认取值**：
    不涉及。
  --datastore_version
    optional    string    query    **参数解释**：
    数仓版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --dr_type
    optional    string    query    **参数解释**：
    容灾类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - az，跨az容灾。
    - region，跨region容灾。
    
    **默认取值**：
    不涉及。
  --primary_cluster_dn_num
    optional    string    query    **参数解释**：
    主集群DN数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --primary_spec_id
    optional    string    query    **参数解释**：
    主集群规格ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --standby_project_id
    optional    string    query    **参数解释**：
    备集群项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --standby_region
    optional    string    query    **参数解释**：
    备集群所在局点。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListAvailableDisasterClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListAvailableDisasterClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "datastore_version": "value",
    "dr_type": "value",
    "primary_cluster_dn_num": "value",
    "primary_cluster_id": "value",
    "primary_spec_id": "value",
    "standby_az_code": "value",
    "standby_project_id": "value",
    "standby_region": "value"
  }
}
```

```bash
hcloud DWS ListAvailableDisasterClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery_clusters.[N].id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  disaster_recovery_clusters.[N].name
    string    **参数解释**：
    集群名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery_clusters": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
