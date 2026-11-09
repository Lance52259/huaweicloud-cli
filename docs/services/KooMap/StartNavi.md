# StartNavi

AR导航是新型的地图导航方法，基于摄像头实时捕捉的实景画面，将地图导航信息通过数字内容的形态叠加在实景画面中，生成虚拟的3D导航指引。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/algo/navi`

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
  --payload.from.x
    required    string    body    X坐标。
  --payload.from.y
    required    string    body    Y坐标。
  --payload.from.z
    required    string    body    Z坐标。
  --payload.to.x
    required    string    body    X坐标。
  --payload.to.y
    required    string    body    Y坐标。
  --payload.to.z
    required    string    body    Z坐标。
  --payload.utm
    required    string    body    地区UTM编码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMap StartNavi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap StartNavi --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "payload": {
      "from": {
        "x": "string",
        "y": "string",
        "z": "string"
      },
      "to": {
        "x": "string",
        "y": "string",
        "z": "string"
      },
      "utm": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMap StartNavi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    integer    接口返回状态码。
    -  0：导航成功
    -  1：起始地点无效
    -  2：目标地点无效
    -  3：未连接
    -  6：栅格数据
    -  8：途径地点无效
  path.[N].linkID
    string    路段ID。
  path.[N].x
    number    X坐标。
  path.[N].y
    number    Y坐标。
  path.[N].z
    number    Z坐标。
  path.[N].floor
    string    楼层信息。
  path.[N].building
    string    楼层的描述。
  path.[N].status
    integer    路段状态。
    -  0：未经计算
    -  1：直行
    -  2：左转
    -  3：左前方
    -  4：左后方
    -  5：右转
    -  6：右前方
    -  7：右后方
    -  8：直梯
    -  9：终止点
    -  10：扶梯
    -  11：楼梯
    -  12：途经点
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "path": [
    {
      "building": "sandadian",
      "floor": "1F",
      "linkID": "",
      "status": 1,
      "x": 447715.97,
      "y": 4418741,
      "z": 35.75
    }
  ],
  "result": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
