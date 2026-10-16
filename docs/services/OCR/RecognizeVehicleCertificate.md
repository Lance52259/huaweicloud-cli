# RecognizeVehicleCertificate

识别车辆合格证中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section11)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/vehicle-certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --image
    optional    string    body    与url二选一。图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片Base64编码示例如/9j/4AAQSkZJRgABAg...，带有多余前缀会产生The image format is not supported报错。
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    
    - true：返回各个文字块区域
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)>。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeVehicleCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeVehicleCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_text_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeVehicleCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.certificate_number
    string    合格证编号。
  result.issue_date
    string    发证日期。
  result.manufacture_name
    string    车辆制造企业名称。
  result.vehicle_brand
    string    车辆品牌。
  result.vehicle_name
    string    车辆名称。
  result.vehicle_model
    string    车辆型号。
  result.vin
    string    车架号。
  result.vehicle_color
    string    车身颜色。
  result.chassis_model
    string    底盘型号。
  result.chassis_id
    string    底盘ID。
  result.chassis_certificate_number
    string    底盘合格证编号。
  result.engine_model
    string    发动机型号。
  result.engine_number
    string    发动机号。
  result.fuel_type
    string    燃料种类。
  result.displacement
    string    排量。
  result.power
    string    功率。
  result.emission_standard
    string    排放标准。
  result.fuel_consumption
    string    油耗。
  result.overall_dimension_length
    string    外廓尺寸-长。
  result.overall_dimension_width
    string    外廓尺寸-宽。
  result.overall_dimension_height
    string    外廓尺寸-高。
  result.container_dimension_length
    string    货厢内部尺寸-长。
  result.container_dimension_width
    string    货厢内部尺寸-宽。
  result.container_dimension_height
    string    货厢内部尺寸-高。
  result.spring_quantity
    string    钢板弹簧片数。
  result.tire_quantity
    string    轮胎数。
  result.tire_size
    string    轮胎规格。
  result.front_wheel_track
    string    轮距-前。
  result.rear_wheel_track
    string    轮距-后。
  result.wheelbase
    string    轴距。
  result.axle_load
    string    轴荷。
  result.axle_quantity
    string    轴数。
  result.steering_form
    string    转向形式。
  result.total_weight
    string    总质量。
  result.equipment_weight
    string    整备质量。
  result.maximum_laden_mass
    string    额定载质量。
  result.mass_utilization_coefficient
    string    载质量利用系数。
  result.traction_weight
    string    准牵引总质量。
  result.maximum_load_mass
    string    半挂车鞍座最大允许总质量。
  result.cab_passenger_capacity
    string    驾驶室准乘人数。
  result.passenger_capacity
    string    额定载客。
  result.max_design_speed
    string    最高设计车速。
  result.manufacture_date
    string    车辆制造日期。
  result.confidence
    object    字段的置信度，取值范围0~1。
    置信度越大，本次识别的字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于字段的准确率。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "axle_load": "xxx/830",
    "axle_quantity": "x",
    "cab_passenger_capacity": "x",
    "certificate_number": "WAS1xxxx2399503",
    "chassis_certificate_number": "x",
    "chassis_id": "x",
    "chassis_model": "x",
    "confidence": {
      "axle_load": 0.9978,
      "axle_quantity": 0.9982,
      "cab_passenger_capacity": 0,
      "certificate_number": 0.9856,
      "chassis_certificate_number": 0,
      "chassis_id": 0,
      "chassis_model": 0,
      "container_dimension_height": 0,
      "container_dimension_length": 0,
      "container_dimension_width": 0,
      "displacement": 0.9954,
      "emission_standard": 0.9864,
      "engine_model": 0.9745,
      "engine_number": 0.9384,
      "equipment_weight": 0.9975,
      "front_wheel_track": 0.9815,
      "fuel_consumption": 0.9952,
      "fuel_type": 0.9845,
      "issue_date": 0.9931,
      "manufacture_date": 0.9856,
      "manufacture_name": 0.9485,
      "mass_utilization_coefficient": 0,
      "max_design_speed": 0.9999,
      "maximum_laden_mass": 0,
      "maximum_load_mass": 0,
      "overall_dimension_height": 0.9982,
      "overall_dimension_length": 0.9995,
      "overall_dimension_width": 0.9996,
      "passenger_capacity": 0.9992,
      "power": 0.9861,
      "rear_wheel_track": 0.9951,
      "spring_quantity": 0,
      "steering_form": 0.9946,
      "tire_quantity": 0.9984,
      "tire_size": 0.9631,
      "total_weight": 0.9863,
      "traction_weight": 0,
      "vehicle_brand": 0.9612,
      "vehicle_color": 0.9645,
      "vehicle_model": 0.9741,
      "vehicle_name": 0.9562,
      "vin": 0.9963,
      "wheelbase": 0.9762
    },
    "container_dimension_height": "x",
    "container_dimension_length": "x",
    "container_dimension_width": "x",
    "displacement": "x197",
    "emission_standard": "GBXXXXX-XXXX",
    "engine_model": "9NR",
    "engine_number": "A2853xx",
    "equipment_weight": "xx40",
    "front_wheel_track": "xx27",
    "fuel_consumption": "xx",
    "fuel_type": "汽油",
    "issue_date": "2022年10月23日",
    "manufacture_date": "2022年10月22日",
    "manufacture_name": "xxxx汽车有限公司",
    "mass_utilization_coefficient": "x",
    "max_design_speed": "xxx",
    "maximum_laden_mass": "x",
    "maximum_load_mass": "x",
    "overall_dimension_height": "14xx",
    "overall_dimension_length": "xx35",
    "overall_dimension_width": "17xx",
    "passenger_capacity": "x",
    "power": "xx",
    "rear_wheel_track": "xx26",
    "spring_quantity": "xx",
    "steering_form": "方向盘",
    "tire_quantity": "x",
    "tire_size": "XXXXX.X",
    "total_weight": "xx70",
    "traction_weight": "x",
    "vehicle_brand": "丰田牌/TOYOTA",
    "vehicle_color": "白",
    "vehicle_model": "TV7xxxxx",
    "vehicle_name": "轿车",
    "vin": "LFMAYxxxxxxx92063",
    "wheelbase": "27xx"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
