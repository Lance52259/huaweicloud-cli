# ListV2xEdges

查询Edge列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/v2x-edges`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码。
  --status
    optional    string    query    **参数说明**：状态。
    
    **取值范围**：
    - UNINSTALLED： 待部署
    - INSTALLED：部署中
    - OFFLINE：离线
    - ONLINE：在线：
    - UPGRADING：升级中
    - DELETING：删除中
```

## 请求示例

1. 执行 `hcloud DRIS ListV2xEdges --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS ListV2xEdges --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DRIS ListV2xEdges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：总数。
  edges.[N].v2x_edge_id
    string    **参数说明**：Edge ID，用于唯一标识一个Edge。
  edges.[N].name
    string    **参数说明**：V2XEdge的名称
    
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
  edges.[N].esn
    string    **参数说明**：设备编码。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  edges.[N].ip
    string    **参数说明**：网络IP，例如127.0.0.1。
  edges.[N].position_description
    string    **参数说明**：安装位置编码，由用户自定义。
    
    **取值范围**：长度不低于1不超过128，只允许字母、数字、下划线（_）的组合。
  edges.[N].location.lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  edges.[N].location.lon
    number    **参数说明**：定义经度数值。东经为正，西经为负。单位°，精度小数点后7位。
  edges.[N].status
    string    **参数说明**：状态。
    
    **取值范围**：
    - UNINSTALLED： 待部署
    - INSTALLED：部署中
    - OFFLINE：离线
    - ONLINE：在线：
    - UPGRADING：升级中
    - DELETING：删除中
  edges.[N].channel_status
    string    **参数说明**：业务通道状态。
  edges.[N].created_time
    string    **参数说明**：创建时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "edges": [
    {
      "channel_status": "ONLINE",
      "created_time": "2020-09-01T01:37:01Z",
      "esn": "ESN0001123234",
      "ip": "127.0.0.1",
      "name": "name",
      "position_description": "test",
      "status": "ONLINE",
      "v2x_edge_id": "74297d76-6f99-4fe2-a435-1e27a524e4c8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
