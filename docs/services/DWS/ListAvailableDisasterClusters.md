# ListAvailableDisasterClusters

该接口用于查询可用的容灾集群列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/disaster-recovery-clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ListAvailableDisasterClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListAvailableDisasterClusters --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ListAvailableDisasterClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
