# CreateTrafficController

创建信号机

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/traffic-controllers`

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
    required    string    body    **参数说明**：序列号。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  --secret
    required    string    body    **参数说明**：第三方信号机设备密钥，输入信号机型号ID后方可填写该字段以设置方信号机设备密码。
  --traffic_controller_id
    required    string    body    **参数说明**：信号机设备ID，全局唯一。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  --description
    optional    string    body    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --ele
    optional    number    body    **参数说明**：定义海拔高程，可选，单位为分米。
  --installation_mode
    optional    string    body    **参数说明**：架设方式。
    
    **取值范围**：
    - columnar：柱式
    - road-side-attach：路侧附着式
    - cantilever：悬臂式
    - gantry：门架式
    - lane-above-attach：车行道上方附着式"
  --lat
    optional    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --link_id
    optional    string    body    **参数说明**：信号机设备所属路段ID。
    
    **取值范围**：长度等于30，只允许大写字母、数字。
  --lon
    optional    number    body    **参数说明**：定义经度数值。东经为正，西经为负,单位°，精度小数点后7位。
  --name
    optional    string    body    **参数说明**：名称。
    
    **取值范围**：长度不超过128，只允许汉字、字母、数字、以及_等字符的组合。
  --pos_description
    optional    string    body    **参数说明**：位置说明。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_等字符的组合。
  --road_name
    optional    string    body    **参数说明**：所属道路名称，比如高速名称。
    
    **取值范围**：长度不超过64，只允许汉字、字母、数字、以及_-等字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS CreateTrafficController --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateTrafficController --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "ele": 1000,
    "esn": "string",
    "installation_mode": "string",
    "lat": 40.1234567,
    "link_id": "string",
    "lon": 116.1234567,
    "name": "string",
    "pos_description": "K08",
    "road_name": "1号高速",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "traffic_controller_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS CreateTrafficController --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  traffic_controller_id
    string    **参数说明**：信号机设备ID，全局唯一。
  esn
    string    "**参数说明**：序列号。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  name
    string    **参数说明**：名称。
  description
    string    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  ele
    number    **参数说明**：定义海拔高程，可选，单位为分米。
  pos_description
    string    **参数说明**：位置说明。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_等字符的组合。
  installation_mode
    string    **参数说明**：架设方式。
    
    **取值范围**：
    - columnar：柱式
    - road-side-attach：路侧附着式
    - cantilever：悬臂式
    - gantry：门架式
    - lane-above-attach：车行道上方附着式
  road_name
    string    **参数说明**：所属道路名称，比如高速名称。
    
    **取值范围**：长度不超过64，只允许汉字、字母、数字、以及_-等字符的组合。
  link_id
    string    **参数说明**：信号机设备所属路段ID。
    
    **取值范围**：长度等于30，只允许大写字母、数字。
  status
    string    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - INITIAL：初始化
  last_modified_time
    string    **参数说明**：最后修改的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  created_time
    string    **参数说明**：创建的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  last_online_time
    string    **参数说明**：最后的在线时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_time": "2022-01-06T09:30:24Z",
  "description": "test001",
  "ele": 116.741,
  "esn": "17598448011929637214623971962555",
  "installation_mode": "columnar",
  "last_modified_time": "2022-01-06T09:30:24Z",
  "last_online_time": null,
  "lat": 40.1234567,
  "link_id": "12345676",
  "lon": 116.1234567,
  "name": "TrafficController001",
  "pos_description": "K08",
  "road_name": "road1",
  "status": "INITIAL",
  "traffic_controller_id": "13229397084005974033576909202199"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
