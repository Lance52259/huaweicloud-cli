# CreateVehicle

创建车辆

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vehicles`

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
  --secret
    required    string    body    **参数说明**：第三方车辆密钥，输入车辆型号ID后方可填写该字段以设置方车辆密码。
  --vehicle_id
    required    string    body    **参数说明**：车辆唯一标识符。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  --access_type
    optional    string    body    **参数说明**：车辆接入网络的方式。
    
    **取值范围**：
    - 5g
    - 4g
    - 3g
    - 2g
    - pc5Only
    - pc5And5g
    - pc5And4g
    - pc5And3g
    - pc5And2g
  --brand
    optional    string    body    **参数说明**：车俩品牌。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  --color
    optional    string    body    **参数说明**：车辆颜色。
    
    **取值范围**：
    - black：黑色
    - white：白色
    - gray：灰色
    - red：红色
    - blue：蓝色
    - yellow：黄色
    - orange：橙色
    - brown：棕色
    - green：绿色
    - purple：紫色
    - cyan：青色
    - pink：粉红色
    - transparent：透明色
    - other：其他
  --description
    optional    string    body    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --fuel_type
    optional    string    body    **参数说明**：定义车辆的燃料动力类。
    
    **取值范围**：
    - unknownFuel：未知
    - gasoline：汽油
    - ethanol：乙醇
    - diesel：柴油
    - electric：电动
    - hybrid：混合燃料类型
    - hydrogen：氢气
    - natGasLiquid：液化天然气
    - natGasComp：压缩天然气
    - propane：丙烷
  --imei
    optional    string    body    **参数说明**：IMEI，OBU上电子序列号。
    
    **取值范围**：长度最小1最大255，支持纯数字的组合。
  --model
    optional    string    body    **参数说明**：车牌型号。
    
    **取值范围**：长度最小1最大64，支持字母、数字、下划线（_）、横杠（-）的组合。
  --obu_id
    optional    string    body    **参数说明**：车载OBU的唯一标识。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  --plate_color
    optional    string    body    **参数说明**：车辆颜色。
    
    **取值范围**：
    - black：黑色
    - white：白色
    - blue：蓝色
    - yellow：黄色
    - green：绿色"
  --plate_no
    optional    string    body    **参数说明**：车牌号。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  --style
    optional    string    body    **参数说明**：车辆年款。
    
    **取值范围**：长度最小1最大64，支持纯数字的组合。
  --vin
    optional    string    body    **参数说明**：VIN码，车辆的17位VIN码。
    
    **取值范围**：长度不超过17，只允许字母、数字字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS CreateVehicle --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateVehicle --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_type": "string",
    "brand": "string",
    "color": "string",
    "description": "string",
    "fuel_type": "string",
    "imei": "string",
    "model": "string",
    "obu_id": "string",
    "plate_color": "string",
    "plate_no": "string",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "style": "string",
    "vehicle_id": "string",
    "vin": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS CreateVehicle --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  vehicle_id
    string    **参数说明**：车辆唯一标识符。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  plate_no
    string    **参数说明**：车牌号。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  vin
    string    **参数说明**：VIN码，车辆的17位VIN码。
    
    **取值范围**：长度不超过17，只允许字母、数字字符的组合。
  obu_id
    string    "**参数说明**：车载OBU的唯一标识。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  imei
    string    **参数说明**：IMEI，OBU上电子序列号。
    
    **取值范围**：长度最小1最大255，支持纯数字的组合。
  brand
    string    **参数说明**：车俩品牌。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  model
    string    **参数说明**：车牌型号。
    
    **取值范围**：长度最小1最大64，支持字母、数字、下划线（_）、横杠（-）的组合。
  style
    string    **参数说明**：车辆年款。
    
    **取值范围**：长度最小1最大64，支持纯数字的组合。
  fuel_type
    string    **参数说明**：定义车辆的燃料动力类。
    
    **取值范围**：
    - unknownFuel：未知
    - gasoline：汽油
    - ethanol：乙醇
    - diesel：柴油
    - electric：电动
    - hybrid：混合燃料类型
    - hydrogen：氢气
    - natGasLiquid：液化天然气
    - natGasComp：压缩天然气
    - propane：丙烷"
  color
    string    **参数说明**：车辆颜色。
    
    **取值范围**：
    - black：黑色
    - white：白色
    - gray：灰色
    - red：红色
    - blue：蓝色
    - yellow：黄色
    - orange：橙色
    - brown：棕色
    - green：绿色
    - purple：紫色
    - cyan：青色
    - pink：粉红色
    - transparent：透明色
    - other：其他"
  plate_color
    string    **参数说明**：车辆颜色。
    
    **取值范围**：
    - black：黑色
    - white：白色
    - blue：蓝色
    - yellow：黄色
    - green：绿色
  access_type
    string    **参数说明**：车辆接入网络的方式。
    
    **取值范围**：
    - 5g
    - 4g 
    - 3g 
    - 2g
    - pc5Only 
    - pc5And5g 
    - pc5And4g 
    - pc5And3g 
    - pc5And2g
  description
    string    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  last_modified_time
    string    **参数说明**：最后修改的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  created_time
    string    **参数说明**：创建的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  last_online_time
    string    **参数说明**：最后的在线时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  status
    string    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - UNKNOWN：未知状态
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_type": "5g",
  "brand": "polo",
  "color": "blue",
  "created_time": "2022-01-06T09:30:24Z",
  "description": "description",
  "fuel_type": "gasoline",
  "imei": "2313523162",
  "model": "model",
  "obu_id": "112412",
  "plate_color": "black",
  "plate_no": "粤B12345",
  "status": "INITIAL",
  "style": "2020",
  "vehicle_id": "13229397084005974033576909202199",
  "vin": "vin121456"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
