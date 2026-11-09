# CreateTasks

该接口用于创建服务作业

- 云服务：CampusGo（CampusGo）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/{{service_name}}/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务API,具体API名称见园区智能体提供的API参考列表中URI描述[API列表](https://support.huaweicloud.com/api-campusgo/campusgo_03_0013.html)
  --input.type
    required    string    body    作业的输入类型，必填。可选类型有obs（对象存储服务存储的文件），vis（视频接入服务的视频流），url（指定的文件地址或取流地址），edgecamera（绑定在IEF的边缘摄像头），edgerestful（从自定义的流媒体服务器通过Restful接口获取取流地址），vcn（VCN设备）。
  --name
    required    string    body    作业的名称
  --service_version
    required    string    body    作业对应服务的版本号
  --description
    optional    string    body    作业的描述
  --edge_pool_id
    optional    string    body    仅边缘作业需填且必填，作业运行指定的边缘运行池ID
  --input.data.[N].bucket
    optional    string    body    OBS桶名，当输入为obs类型是必选
  --input.data.[N].certificate_check
    optional    boolean    body    是否需要对https请求进行证书校验，当输入为edgerestful类型时必选
  --input.data.[N].device_id
    optional    string    body    VCN设备ID，当输入为vcn类型时必选
  --input.data.[N].headers
    optional    object    body    获取视频流的restful请求携带的请求头，当输入为edgerestful类型时可选
  --input.data.[N].id
    optional    string    body    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必选
  --input.data.[N].index
    optional    integer    body    可选，当前输入的序号，从0开始递增，不可重复
  --input.data.[N].path
    optional    string    body    OBS的路径，当输入为obs类型时必选
  --input.data.[N].rtsp_path_in_response
    optional    string    body    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必选
  --input.data.[N].stream_name
    optional    string    body    VIS的视频流名称，当输入为vis类型时必选
  --input.data.[N].stream_type
    optional    integer    body    准备进行分析的码流，其中1代表主码流，2代表子码流1,3代表子码流2，当输入为vcn类型时可选
  --input.data.[N].url
    optional    string    body    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url或者edgerestful类型时必选
  --input.vcn.ip
    optional    string    body    VCN服务器的IP地址
  --input.vcn.password
    optional    string    body    VCN服务器的与账号对应的密码
  --input.vcn.port
    optional    integer    body    VCN服务器的端口号
  --input.vcn.username
    optional    string    body    VCN服务器的账号名
  --output.dis.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  --output.dis.stream_name
    optional    string    body    DIS流名称
  --output.localpath.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  --output.localpath.mount_source_path
    optional    string    body    挂载的源路径，存放作业运行结果的路径，必须为linux路径
  --output.obs.bucket
    optional    string    body    OBS桶名
  --output.obs.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  --output.obs.path
    optional    string    body    OBS的路径
  --output.webhook.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  --output.webhook.headers
    optional    object    body    结果回调时需要携带的请求头
  --output.webhook.url
    optional    string    body    结果回调地址
  --resource_order_id
    optional    string    body    作业指定的算法能力包包周期订单ID
  --service_config.common
    optional    object    body    根据不同服务，填写对应的服务配置参数json结构体
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CampusGo CreateTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CampusGo CreateTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "flowcount task test",
    "edge_pool_id": "6be5aaxxxxxxxxxxxxxxxxxxxxde56ac",
    "input": {
      "data": [
        {
          "bucket": "obs-iva",
          "certificate_check": false,
          "device_id": "46459876132169871364#abb6541c6d546c65ffee16ebaf5ce9ca",
          "headers": {
            "Content-Type": "application/json"
          },
          "id": "dd8xxxxx-xxxx-xxxx-xxxx-xxxxxx2f5bcb",
          "index": 0,
          "path": "/input/test.mp4",
          "rtsp_path_in_response": "data/url",
          "stream_name": "stream-test",
          "stream_type": 1,
          "url": "https://livestream.com/live/stream-test"
        }
      ],
      "type": "obs",
      "vcn": {
        "ip": "10.10.10.10",
        "password": "password@test",
        "port": 60,
        "username": "user_test"
      }
    },
    "name": "flowcount-task",
    "output": {
      "dis": {
        "data_category": [
          {}
        ],
        "stream_name": "dis-test"
      },
      "localpath": {
        "data_category": [
          {}
        ],
        "mount_source_path": "/usr/local/"
      },
      "obs": {
        "bucket": "obs-iva",
        "data_category": [
          {}
        ],
        "path": "output/"
      },
      "webhook": {
        "data_category": [
          {}
        ],
        "headers": {
          "appId": "10000000",
          "appKey": "24bnaxxxxxxxxxxxxxxxj9sdf"
        },
        "url": "https://api.huawei.com/v1/tasks"
      }
    },
    "resource_order_id": "da64bexxxxxxxxxxxxxxxxxxxxeca64f",
    "service_config": {
      "common": {
        "attribute_detection_sw": 1,
        "heatmap_detection_interval": 60,
        "heatmap_detection_sw": 0,
        "heatmap_point_interval": 4,
        "line_count_interval": 2,
        "line_detection_sw": 1,
        "region_count_interval": 2,
        "region_detection_sw": 1,
        "target_roi": null
      }
    },
    "service_version": "1.0"
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CampusGo CreateTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].id
    string    创建出的服务作业ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "id": "f98acbxxxxxxxxxxxxxxxxxxxx011462"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
