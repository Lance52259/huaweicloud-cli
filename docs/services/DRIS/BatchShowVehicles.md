# BatchShowVehicles

查询车辆列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vehicles`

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
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数，默认值为10，取值范围为0-20的整数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码， offset大于等于0，默认取值为0。
  --status
    optional    string    query    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - INITIAL：初始化
  --vehicle_id
    optional    string    query    **参数说明**：车辆唯一标识符。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
```

## 请求示例

1. 执行 `hcloud DRIS BatchShowVehicles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS BatchShowVehicles --skeleton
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
    "vehicle_id": "value"
  }
}
```

```bash
hcloud DRIS BatchShowVehicles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：返回车辆的总体数量。
  vehicles.[N].vehicle_id
    string    **参数说明**：车辆唯一标识符。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  vehicles.[N].plate_no
    string    **参数说明**：车牌号。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  vehicles.[N].vin
    string    **参数说明**：VIN码，车辆的17位VIN码。
    
    **取值范围**：长度不超过17，只允许字母、数字字符的组合。
  vehicles.[N].obu_id
    string    "**参数说明**：车载OBU的唯一标识。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
  vehicles.[N].imei
    string    **参数说明**：IMEI，OBU上电子序列号。
    
    **取值范围**：长度最小1最大255，支持纯数字的组合。
  vehicles.[N].brand
    string    **参数说明**：车俩品牌。
    
    **取值范围**：长度最小1最大64，支持中文、字母、数字、下划线（_）、横杠（-）的组合。
  vehicles.[N].model
    string    **参数说明**：车牌型号。
    
    **取值范围**：长度最小1最大64，支持字母、数字、下划线（_）、横杠（-）的组合。
  vehicles.[N].style
    string    **参数说明**：车辆年款。
    
    **取值范围**：长度最小1最大64，支持纯数字的组合。
  vehicles.[N].fuel_type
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
  vehicles.[N].color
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
  vehicles.[N].plate_color
    string    **参数说明**：车辆颜色。
    
    **取值范围**：
    - black：黑色
    - white：白色
    - blue：蓝色
    - yellow：黄色
    - green：绿色
  vehicles.[N].access_type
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
  vehicles.[N].description
    string    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  vehicles.[N].last_modified_time
    string    **参数说明**：最后修改的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  vehicles.[N].created_time
    string    **参数说明**：创建的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  vehicles.[N].last_online_time
    string    **参数说明**：最后的在线时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  vehicles.[N].status
    string    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - UNKNOWN：未知状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "vehicles": [
    {
      "access_type": "5g",
      "brand": "Huawei",
      "color": "white",
      "created_time": "2020-09-01T01:37:01Z",
      "description": "description",
      "fuel_type": "gasoline",
      "imei": "987954asdfasdf",
      "last_modified_time": "2020-09-01T01:37:01Z",
      "last_online_time": "2020-11-01T01:37:01Z",
      "model": "Huawei",
      "obu_id": "OBU_007",
      "plate_color": "black",
      "plate_no": "Huawei",
      "status": "OFFLINE",
      "style": "2022",
      "vehicle_id": "12302463411926825917269660281057",
      "vin": "74512845126"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
