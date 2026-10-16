# BatchShowIpcs

获取多个IPC资源

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cameras`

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
    optional    string    query    **参数说明**：摄像机的状态。
    
    **取值范围**：
    
    - ONLINE：在线 
    
    - OFFLINE：离线
    
    - INITIAL：初始化
    
    - UNKNOWN：未知 
    
    - SLEEP：休眠
  --v2x_edge_id
    optional    string    query    **参数说明**：Edge ID，用于唯一标识一个Edge，创建Edge后获得。方法参见 [创建Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0078.html)。
```

## 请求示例

1. 执行 `hcloud DRIS BatchShowIpcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS BatchShowIpcs --skeleton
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
    "status": "value",
    "v2x_edge_id": "value"
  }
}
```

```bash
hcloud DRIS BatchShowIpcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：总数
  ipcs.[N].camera_id
    string    **参数说明**：摄像头ID，console界面查询摄像头IPC列表中的设备Id。
  ipcs.[N].v2x_edge_id
    string    **参数说明**：Edge ID，用于唯一标识一个Edge，创建Edge后获得。方法参见 [创建Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0078.html)。
  ipcs.[N].name
    string    **参数说明**：摄像头名称。
  ipcs.[N].cross_id
    string    **参数说明**：摄像头所感知的路口或者路段的Id。
  ipcs.[N].focal_type
    string    **参数说明**：摄像头聚焦类型。
    
    - long：长焦
    
    - short：短焦
  ipcs.[N].parent_connect_code
    string    **参数说明**：摄像头连接的ITS800的互联编码。
  ipcs.[N].connect_code
    string    **参数说明**：摄像头的互联编码。
  ipcs.[N].description
    string    **参数说明**：描述。
  ipcs.[N].esn
    string    **参数说明**：IPC的设备编码。
  ipcs.[N].ip
    string    **参数说明**：该摄像头的ip地址。
  ipcs.[N].status
    string    **参数说明**：摄像机的状态。
    
    **取值范围**：
    
    - ONLINE：在线 
    
    - OFFLINE：离线
    
    - INITIAL：初始化
    
    - UNKNOWN：未知 
    
    - SLEEP：休眠
  ipcs.[N].created_time
    string    **参数说明**：创建时间。
              
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  ipcs.[N].last_modified_time
    string    **参数说明**：最后修改时间。
              
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  ipcs.[N].last_online_time
    string    **参数说明**：最后在线时间。
            
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "ipcs": [
    {
      "camera_id": "8f6a6e23-f245-412a-92b7-4c4944284418",
      "connect_code": "code",
      "created_time": "2021-12-23T12:59:43.935Z",
      "cross_id": "code",
      "description": "test",
      "esn": "124546416113",
      "focal_type": "long",
      "ip": "127.0.0.1",
      "last_modified_time": "2021-12-23T12:59:43.935Z",
      "last_online_time": "2021-12-23T12:59:43.935Z",
      "name": "camera2",
      "parent_connect_code": "connectcode",
      "status": "ONLINE",
      "v2x_edge_id": "99678cc3-1665-4cc0-be01-b69346094542"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
