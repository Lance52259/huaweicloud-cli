# CreateRsu

创建RSU

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/rsus`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --esn
    required    string    body    **参数说明**：RSU的设备序列号。
    
    **取值范围**：只允许字母、数字、下划线（_）的组合。
  --name
    required    string    body    **参数说明**：RSU的名字。
    
    **取值范围**：长度不低于1不超过128，只允许中文、字母、数字、下划线（_）、连接符（-）的组合。
  --related_edge_num
    required    integer    body    **参数说明**：RSU可关联的Edge的数量。
  --description
    optional    string    body    **参数说明**：RSU的描述。
    
    **取值范围**：只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文分号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
  --intersection_id
    optional    string    body    **参数说明**：在地图中，rsu所在区域对应的路口ID，也即区域ID拼接路口ID，格式为：region-node_id。其中路网最基本的构成即节点和节点之间连接的路段。节点可以是路口，也可以是一条 路的端点。一个节点的ID在同一个区域内是唯一的。
  --ip
    optional    string    body    **参数说明**：RSU的IP。满足IP的格式，例如127.0.0.1。
  --position_description
    optional    string    body    **参数说明**：安装位置编码，由用户自定义。
    
    **取值范围**：长度不低于1不超过128，只允许字母、数字、下划线（_）的组合。
  --rsu_model_id
    optional    string    body    **参数说明**：RSU型号ID，用于唯一标识一个RSU型号，在平台创建RSU型号后由平台分配获得，获取方法可参见 [创建RSU型号](https://support.huaweicloud.com/api-v2x/v2x_04_0020.html)。
    
    **取值范围**：长度不低于1不超过36，只允许字母、数字、连接符（-）的组合。
    
    **该字段仅供使用MQTT协议RSU设备的用户输入。使用websocket协议RSU设备的用户需忽略此字段。**
  --secret
    optional    string    body    **参数说明**：MQTT协议RSU密钥，若携带了rsu_model_id参数，则该字段必填。RSU创建后该字段无法修改，查询RSU及查询RSU列表时该字段均不返回。
    
    **取值范围**：只允许数字、小写字母a-f、大写字母A-F的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS CreateRsu --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateRsu --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "esn": "13518098671442480164720973683901",
    "intersection_id": "1-301",
    "ip": "127.0.0.1",
    "name": "RSU001",
    "position_description": "K08",
    "related_edge_num": 0,
    "rsu_model_id": "string",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS CreateRsu --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rsu_id
    string    **参数说明**：RSU的唯一标识符，在平台创建RSU时由平台生成。
  name
    string    **参数说明**：RSU的名字。
    
    **取值范围**：长度不低于1不超过128，只允许中文、字母、数字、下划线（_）、连接符（-）的组合。
  description
    string    **参数说明**：RSU的描述。
    
    **取值范围**：只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文分号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
  esn
    string    **参数说明**：RSU的设备序列号。
    
    **取值范围**：只允许字母、数字、下划线（_）的组合。
  last_modified_time
    string    **参数说明**：最后修改的时间。
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
    
    例如 2020-09-01T01:37:01Z
  created_time
    string    **参数说明**：创建的时间。
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
    
    例如 2020-09-01T01:37:01Z
  last_online_time
    string    **参数说明**：最后的在线时间。
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
    
    例如 2020-09-01T01:37:01Z
  ip
    string    **参数说明**：RSU的IP。满足IP的格式，例如127.0.0.1。
  position_description
    string    **参数说明**：安装位置编码，由用户自定义。
    
    **取值范围**：长度不低于1不超过128，只允许字母、数字、下划线（_）的组合。
  location.lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  location.lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  status
    string    **参数说明**：RSU设备状态。
    
    **取值范围**：
    
    - ONLINE：在线
    
    - OFFLINE：离线
    
    - INITIAL：初始化
    
    - UNKNOWN：未知
  rsu_model_id
    string    **参数说明**：RSU型号ID，用于唯一标识一个RSU型号，在平台创建RSU型号后由平台分配获得，获取方法可参见 [创建RSU型号](https://support.huaweicloud.com/api-v2x/v2x_04_0020.html)。
    
    **取值范围**：长度不低于1不超过36，只允许字母、数字、连接符（-）的组合。
    
    **该字段仅供使用MQTT协议RSU设备的用户输入。使用websocket协议RSU设备的用户需忽略此字段。**
  intersection_id
    string    **参数说明**：在地图中，rsu所在区域对应的路口ID，也即区域ID拼接路口ID，格式为：region-node_id。其中路网最基本的构成即节点和节点之间连接的路段。节点可以是路口，也可以是一条 路的端点。一个节点的ID在同一个区域内是唯一的。
  related_edge_num
    integer    **参数说明**：RSU可关联的Edge的数量。
  software_version
    string    **参数说明**：RSU的软件版本，由RSU上报其软件版本。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_time": "2020-09-01T01:37:01Z",
  "description": "TEST",
  "esn": "13518098671442480164720973683901",
  "intersection_id": "1-301",
  "ip": "127.0.0.1",
  "last_modified_time": "2020-09-01T01:37:01Z",
  "last_online_time": "2020-09-01T01:37:01Z",
  "location": {
    "lat": 40.1234567,
    "lon": 116.1234567
  },
  "name": "RSU001",
  "position_description": "K08",
  "related_edge_num": 0,
  "rsu_id": "b58efc27-a6e5-4bca-9d12-c76ecfe3f102",
  "rsu_model_id": "27652459499824704332521974743806",
  "software_version": "V100X00XX00X325",
  "status": "ONLINE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
