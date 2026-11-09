# CreateV2xEdge

创建Edge

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/v2x-edges`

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
    required    string    body    **参数说明**：设备编码。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  --name
    required    string    body    **参数说明**：名称。
    
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
  --camera_ids.[N]
    optional    array<string>    body    **参数说明**：摄像头ID列表。
  --description
    optional    string    body    **参数说明**：Edge描述。
  --edge_advance_config
    optional    object    body    **参数说明**：Edge高级配置（请谨慎修改，错误配置将导致edge不可用），Json格式；如果想要删除整个edge_advance_config可以填写空Object（例如:{}）。如果想移除某个配置项，直接从配置数据中移除相应的属性即可
  --edge_general_config.avp_enabled
    optional    boolean    body    **参数说明**：AVP场景。
  --edge_general_config.gat1400_password
    optional    string    body    **参数说明**：1400接口密码。
    
    **取值范围**：
      1.密码必须包含如下至少两种字符的组合:
        －一个小写字母；
        －一个大写字母；
        －一个数字；
        －一个特殊字符：`~!@#$%^&*()-_=+\|[{}];:'",<.>/?  和空格
      2.gat1400密码不能与gat1400用户名相同
  --edge_general_config.gat1400_username
    optional    string    body    **参数说明**：1400接口用户名。
    
    **取值范围**：长度不小于8，不大于32，只允许数字字母下划线组合，且不能以数字下划线开头，不能有中文和特殊字符，gat1400用户名不能与gat1400密码相同。
  --edge_general_config.log_level
    optional    string    body    **参数说明**：应用日志级别，可选项：on/off，默认关闭。
  --edge_general_config.password
    optional    string    body    **参数说明**：密码。
  --edge_general_config.ramp_detection_length
    optional    number    body    **参数说明**：匝道检测长度，单位：米。
  --edge_general_config.road_detection_length
    optional    number    body    **参数说明**：道路检测长度，单位：米。
  --edge_general_config.rsi_positioning_enabled
    optional    boolean    body    **参数说明**：RSI事件定位功能。
  --edge_general_config.rsm_enabled
    optional    boolean    body    **参数说明**：RSM上报：默认不上报。
  --edge_general_config.time_compensate
    optional    boolean    body    **参数说明**：时延补偿：是否启动Edge时延补偿功能。
  --edge_general_config.user_name
    optional    string    body    **参数说明**：ITS800鉴权用的用户名和密码。
  --hardware_type
    optional    string    body    **参数说明**：硬件类型。
    
    **取值范围**：ITS800 或者 ATLAS
  --ip
    optional    string    body    **参数说明**：网络IP。例如127.0.0.1。
  --local_rsus.[N]
    optional    array<string>    body    **参数说明**：Edge关联的本地RSU列表。
  --location.lat
    optional    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --location.lon
    optional    number    body    **参数说明**：定义经度数值。东经为正，西经为负。单位°，精度小数点后7位。
  --port
    optional    integer    body    **参数说明**：ITS800,ATLAS 端口号。
  --position_description
    optional    string    body    **参数说明**：安装位置编码，由用户自定义。
    
    **取值范围**：长度不低于1不超过128，只允许字母、数字、下划线（_）的组合。
  --radar_ids.[N]
    optional    array<string>    body    **参数说明**：雷达ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS CreateV2xEdge --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateV2xEdge --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "camera_ids": [
      {}
    ],
    "description": "string",
    "edge_advance_config": {
      "key": "value",
      "key1": {
        "inner_key1": "inner_value1"
      }
    },
    "edge_general_config": {
      "avp_enabled": true,
      "gat1400_password": "a!123456",
      "gat1400_username": "dris_user",
      "log_level": "off",
      "password": "123456789",
      "ramp_detection_length": 0,
      "road_detection_length": 0,
      "rsi_positioning_enabled": true,
      "rsm_enabled": true,
      "time_compensate": true,
      "user_name": "dris_user"
    },
    "esn": "2102312ETX10K7000037",
    "hardware_type": "ITS800",
    "ip": "127.0.0.1",
    "local_rsus": [
      {}
    ],
    "location": {
      "lat": 0,
      "lon": 0
    },
    "name": "NAMEMC007",
    "port": 0,
    "position_description": "K08",
    "radar_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS CreateV2xEdge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  v2x_edge_id
    string    **参数说明**：Edge ID，用于唯一标识一个Edge
  name
    string    **参数说明**：名称。
    
    **取值范围**：长度不低于1不超过128，只允许中文、字母、数字、下划线（_）、连接符（-）的组合。
  description
    string    **参数说明**：Edge描述。
    
    **取值范围**：长度不超过255，只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文引号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
  esn
    string    **参数说明**：设备编码。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  ip
    string    **参数说明**：网络IP，例如127.0.0.1。
  port
    integer    ITS800,ATLAS 端口号
  hardware_type
    string    **参数说明**：硬件类型。
    
    **取值范围**：ITS800 或者 ATLAS
  position_description
    string    **参数说明**：安装位置编码，由用户自定义。
    
    **取值范围**：长度不低于1不超过128，只允许字母、数字、下划线（_）的组合。
  location.lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  location.lon
    number    **参数说明**：定义经度数值。东经为正，西经为负。单位°，精度小数点后7位。
  camera_ids.[N]
    array<string>    **参数说明**：摄像头ID列表。
  radar_ids.[N]
    array<string>    **参数说明**：雷达ID列表。
  local_rsus.[N]
    array<string>    **参数说明**：Edge关联的本地RSU列表。
  edge_general_config.avp_enabled
    boolean    **参数说明**：AVP场景。
  edge_general_config.rsm_enabled
    boolean    **参数说明**：RSM上报：默认不上报。
  edge_general_config.time_compensate
    boolean    **参数说明**：时延补偿：是否启动Edge时延补偿功能。
  edge_general_config.rsi_positioning_enabled
    boolean    **参数说明**：RSI事件定位功能。
  edge_general_config.log_level
    string    **参数说明**：应用日志级别
    
    **取值范围**：on/off，默认关闭。
  edge_general_config.road_detection_length
    number    **参数说明**：道路检测长度，单位：米。
  edge_general_config.ramp_detection_length
    number    **参数说明**：匝道检测长度，单位：米。
  edge_general_config.gat1400_username
    string    **参数说明**：1400接口用户名。
    
    **取值范围**：长度不小于8，不大于32，只允许数字字母下划线组合，且不能以数字下划线开头，不能有中文和特殊字符，gat1400用户名不能与gat1400密码相同。
  edge_general_config.user_name
    string    **参数说明**：ITS800鉴权用的用户名和密码。
  edge_advance_config
    object    Edge高级配置，Json格式
  status
    string    "**参数说明**：状态。
    
    **取值范围**：
    - UNINSTALLED： 待部署
    - INSTALLED：部署中
    - OFFLINE：离线
    - ONLINE：在线：
    - UPGRADING：升级中
    - DELETING：删除中
  node_id
    string    边缘管理服务返回的node_id，用于关联EdgeManager的资源
  created_time
    string    **参数说明**：创建时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  last_modified_time
    string    **参数说明**：创建时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "camera_ids": [
    "ab6cb4ca-bc7a-4b3d-8629-7212c5d9a6b0"
  ],
  "created_time": "2020-09-01T01:37:01Z",
  "description": "test",
  "edge_advance_config": {
    "testKey": "testValue"
  },
  "edge_general_config": {
    "avp_enabled": true,
    "gat1400_username": "dris_user",
    "log_level": "off",
    "ramp_detection_length": 10,
    "road_detection_length": 10,
    "rsm_enabled": true,
    "time_compensate": true,
    "user_name": "dris_user"
  },
  "esn": "ESN01234567",
  "hardware_type": "ATLAS",
  "ip": "127.0.0.1",
  "last_modified_time": "2020-09-01T01:37:01Z",
  "local_rsus": [
    "rsu_test_01"
  ],
  "location": {
    "lat": 22.4,
    "lon": 124
  },
  "name": "name",
  "node_id": "536434354358674544874543587",
  "port": "8880",
  "position_description": "testtest",
  "radar_ids": [
    "ab6cb4ca-bc7a-4b3d-8629-7212c5d9a6b0"
  ],
  "status": "INSTALLED",
  "v2x_edge_id": "ab6cb4ca-bc7a-4b3d-8629-7212c5d9a6b0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
