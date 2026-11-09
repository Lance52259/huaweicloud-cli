# StartVps

视觉定位是根据图像耦合GPS数据确定设备的位置的一项技术。首先通过拍摄一系列具有已知位置的图像并分析它们的关键视觉特征（例如建筑物或桥梁的轮廓）来创建地图，以创建这些视觉特征的大规模且可快速搜索的索引。将设备图像中的特征与索引中的特征进行比较，可获得目标设备的位姿。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/algo/vps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --Uuid
    required    string    header    设备或者用户唯一标识。
  --App-Id
    optional    string    header    可选项，场景模板分配的app_id；若无，置空。
  --X-Trace-Id
    optional    string    header    追踪请求ID。
  --payload.camera.cx
    required    integer    body    相机内参，相机光心坐标cx。
  --payload.camera.cy
    required    integer    body    相机内参，相机光心坐标cy。
  --payload.camera.fx
    required    number    body    相机内参，焦距fx。
  --payload.camera.fy
    required    number    body    相机内参，焦距fy。
  --payload.gps.[N].accuracy
    required    number    body    误差值。
  --payload.gps.[N].latitude
    required    number    body    纬度。
  --payload.gps.[N].longitude
    required    number    body    经度。
  --payload.imu.[N].accuracy
    required    number    body    误差值。
  --payload.imu.[N].azimuth
    required    number    body    欧拉角参数。
  --payload.imu.[N].pitch
    required    number    body    欧拉角参数。
  --payload.imu.[N].qw
    required    number    body    旋转向量qw。
  --payload.imu.[N].qx
    required    number    body    旋转向量qx。
  --payload.imu.[N].qy
    required    number    body    旋转向量qy。
  --payload.imu.[N].qz
    required    number    body    旋转向量qz。
  --payload.imu.[N].roll
    required    number    body    欧拉角参数。
  --payload.slam.[N].qw
    required    number    body    旋转向量qw。
  --payload.slam.[N].qx
    required    number    body    旋转向量qx。
  --payload.slam.[N].qy
    required    number    body    旋转向量qy。
  --payload.slam.[N].qz
    required    number    body    旋转向量qz。
  --payload.slam.[N].x
    required    number    body    坐标参数x。
  --payload.slam.[N].y
    required    number    body    坐标参数y。
  --payload.slam.[N].z
    required    number    body    坐标参数z。
  --payload.user.image
    required    string    body    base64编码的图片信息。
  --payload.user.requestType
    optional    integer    body    请求的设备类型。
    - 0：安卓手机
    - 1：IOS手机
    - 2：安卓web端
    - 3：IOS web端
    - 4：AR眼镜
  --payload.user.vpsMode
    optional    string    body    vps的运行模式，目前支持FullMode。
  --payload.user.vpsType
    optional    string    body    vps的定位方法，目前支持GVPS。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMap StartVps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap StartVps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "payload": {
      "camera": {
        "cx": 320,
        "cy": 240,
        "fx": 488.98218,
        "fy": 488.98218
      },
      "gps": [
        {
          "accuracy": 330,
          "latitude": 31.24792009533886,
          "longitude": 121.60036508716063
        }
      ],
      "imu": [
        {
          "accuracy": 0,
          "azimuth": 1,
          "pitch": 3,
          "qw": 0.6881211679439231,
          "qx": 0.725345792681343,
          "qy": 0.006287566677248894,
          "qz": -0.01797792458112125,
          "roll": 92
        }
      ],
      "slam": [
        {
          "qw": -0.6814298249999999,
          "qx": 0.08979502499999997,
          "qy": -0.06832012500000001,
          "qz": 0.7231338949999999,
          "x": 0,
          "y": 0,
          "z": 0
        }
      ],
      "user": {
        "image": "",
        "requestType": 2,
        "vpsMode": "",
        "vpsType": ""
      }
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMap StartVps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  utmcode
    string    地区UTM编码。
  isCalibrationSucc
    boolean    是否启用在线云标定。
    -  false：否
    -  true：是
  cacheData
    string    缓存数据。
  pose.r.[N]
    array<number>    VPS姿态矩阵，按照左上到右下排列。
  pose.t.[N]
    array<number>    VPS位置，分别为XYZ值。
  pose.confidence
    number    VPS结果置信度。
  pose.K.[N]
    array<number>    在线云标定默认内参。
  requestId
    string    请求id。
  couplingTime
    integer    根据云端负载建议端侧重定位时间（单位ms），int类型默认值15000。
  vpsMode
    integer    建议预检测模式。
    - 0：gvps
    - 1：lod
  processMode
    string    云端处理模式。
    - gvps：高精视觉定位
    - lodvps：模型视觉定位
  vpsFloor
    integer    楼层信息。
  VpsCode
    integer    状态码。
  retry
    integer    限制端侧手动单击的时间间隔（单位ms），默认值3000。
  status
    string    请求结果是否成功。
    - succeeded：成功
    - failed：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "VpsCode": 0,
  "cacheData": "",
  "couplingTime": 15000,
  "isCalibrationSucc": true,
  "pose": {
    "K": [
      424.80377197265625,
      424.80377197265625,
      320,
      240
    ],
    "confidence": 1,
    "r": [
      0.001271471388950618,
      -0.839397573472261,
      0.5435164183439053,
      0.0633623414488142,
      0.5424923314377308,
      0.837667764699931,
      -0.9979897780271253,
      0.033373402285880926,
      0.05387595913980364
    ],
    "t": [
      366683.88293374813,
      3457912.687476058,
      43.3518069547492
    ]
  },
  "processMode": "GVPS",
  "requestId": "fb98ec111bce7e8af285e3ddda182457",
  "retry": 3000,
  "status": "succeeded",
  "utmcode": "51N",
  "vpsFloor": 9,
  "vpsMode": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
