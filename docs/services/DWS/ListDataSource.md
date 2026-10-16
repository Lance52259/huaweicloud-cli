# ListDataSource

该接口用于查询数据源。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListDataSource --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_sources.[N].id
    string    **参数解释**：
    数据源ID。
    **取值范围**：
    不涉及。
  data_sources.[N].name
    string    **参数解释**：
    数据源名称。
    **取值范围**：
    不涉及。
  data_sources.[N].type
    string    **参数解释**：
    外部数据源类型。
    **取值范围**：
    - OBS: obs数据源。
    - LAKE_FORMATION: lake_formation数据源。
    - MRS: mrs数据源。
  data_sources.[N].connect_info
    string    **参数解释**：
    数据库。
    **取值范围**：
    不涉及。
  data_sources.[N].user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  data_sources.[N].version
    string    **参数解释**：
    版本。
    **取值范围**：
    不涉及。
  data_sources.[N].configure_status
    string    **参数解释**：
    配置状态。
    **取值范围**：
    - 100: CREATING，创建中。
    - 200: ACTIVE，已可用。
    - 300: FAILED，已失败。
    - 400: DELETED，已删除。
    - 401: DELETING，删除中。
    - 500: UPDATING，更新中。
    - 600: PENDING_REBOOT，待重启。
  data_sources.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - 100: CREATING, 创建中。
    - 200: AVAILABLE, 可用。
    - 300: FAILED, 失败。
    - 303: CREATE_FAILED, 创建失败。
    - 400: DELETED, 已删除。
    - 304: DELETING, 删除中。
    - 302: DELETE_FAILED, 删除失败。
    - 800: FROZEN, 冻结。
    - 801: POLICE_FROZEN, 警方冻结。
    - 910: STOPPING, 停止中。
    - 900: STOPPED, 已停止。
    - 920: STARTING, 启动中。
  data_sources.[N].data_source_id
    string    **参数解释**：
    外部数据源ID。
    **取值范围**：
    不涉及。
  data_sources.[N].created
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  data_sources.[N].updated
    string    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  data_sources.[N].data_source_updated
    string    **参数解释**：
    数据源更新时间。
    **取值范围**：
    不涉及。
  data_sources.[N].extend_properties
    object    **参数解释**：
    扩展信息。
    **取值范围**：
    不涉及。
  data_sources.[N].description
    string    **参数解释**：
    描述。
    **取值范围**：
    不涉及。
  data_sources.[N].fail_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
  project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  type
    string    **参数解释**：
    数据源类型。
    **取值范围**：
    - OBS: obs数据源。
    - LAKE_FORMATION: lake_formation数据源。
    - MRS: mrs数据源。
  count
    integer    **参数解释**：
    总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "a07cb2f7-b17e-4d95-923b-a33d0c884d37",
  "count": 5,
  "data_sources": [
    {
      "configure_status": "300",
      "connect_info": "gaussdb",
      "created": "2022-10-30T07:38:33",
      "description": "xxx",
      "extend_properties": {},
      "fail_reason": "",
      "id": "8010dbc0-c1d2-48d6-87eb-3229f9195fed",
      "name": "tes54",
      "type": "OBS",
      "user_name": "DWSAccessOBS"
    }
  ],
  "project_id": "0536cdee2200d5912f7cc00b877980f1",
  "type": "OBS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
