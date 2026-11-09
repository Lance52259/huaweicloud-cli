# GetPackageById

获取数据包详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/packages/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    数据包ID，以DPK开头，加7-13位数字
```

## 请求示例

```bash
hcloud Octopus GetPackageById --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  payload
    string    实际返回信息
  payload.item
    string    数据包详细信息
  payload.item.id
    string    数据包id
  payload.item.user_id
    string    用户id
  payload.item.project_id
    string    项目id
  payload.item.dcl_id
    string    导入任务id
  payload.item.status
    string    数据包状态
  payload.item.name
    string    数据包名称
  payload.item.data_type
    string    数据包类型
  payload.item.data_source
    string    传输方式
  payload.item.storage_size
    integer    数据包大小
  payload.item.recycled_time
    integer    数据包放入回收站时间，UTC标准时间毫秒时间戳(若数据包没有放入回收站，则没有此字段)
  payload.item.vehicle_id
    integer    车辆id(数据包导入失败，此字段不会返回)
  payload.item.create_at
    integer    数据包创建时间，UTC标准时间毫秒时间戳
  payload.item.update_at
    integer    数据包更新时间，UTC标准时间毫秒时间戳
  payload.item.collection_info
    string    数据包收集信息(数据转换算子运行失败，此字段不会返回)
  payload.item.collection_info.cardrive
    string    车辆信息
  payload.item.collection_info.cardrive.collect_time
    string    数据包采集时间
  payload.item.collection_info.cardrive.station
    string    数据包采集站点(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.car
    string    采集车信息
  payload.item.collection_info.cardrive.car.vehicle_name
    string    车辆名称
  payload.item.collection_info.cardrive.car.calibration_id
    integer    标定id(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.route
    string    数据包采集路线(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.mode
    string    数据包采集模式(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.tags.[N]
    array<integer>    数据包标签列表(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.segments.[N].time
    string    场景片段时间段
  payload.item.collection_info.cardrive.segments.[N].tags.[N]
    array<string>    场景片段标签列表
  payload.item.collection_info.cardrive.description
    string    数据包描述信息(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.speed
    string    数据包采集时车辆速速(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.folders
    string    传感器信息
  payload.item.collection_info.folders.camera.[N].name
    string    传感器名称
  payload.item.collection_info.folders.camera.[N].format
    string    数据格式
  payload.item.collection_info.folders.camera.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.camera.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.lidar.[N].name
    string    传感器名称
  payload.item.collection_info.folders.lidar.[N].format
    string    数据格式
  payload.item.collection_info.folders.lidar.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.lidar.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.radar.[N].name
    string    传感器名称
  payload.item.collection_info.folders.radar.[N].format
    string    数据格式
  payload.item.collection_info.folders.radar.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.radar.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.gnss.[N].name
    string    传感器名称
  payload.item.collection_info.folders.gnss.[N].format
    string    数据格式
  payload.item.collection_info.folders.gnss.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.gnss.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.vehicle.[N].name
    string    传感器名称
  payload.item.collection_info.folders.vehicle.[N].format
    string    数据格式
  payload.item.collection_info.folders.vehicle.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.vehicle.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.ego_tf.[N].name
    string    传感器名称
  payload.item.collection_info.folders.ego_tf.[N].format
    string    数据格式
  payload.item.collection_info.folders.ego_tf.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.ego_tf.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.object_array_vision.[N].name
    string    传感器名称
  payload.item.collection_info.folders.object_array_vision.[N].format
    string    数据格式
  payload.item.collection_info.folders.object_array_vision.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.object_array_vision.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.traffic_light_info.[N].name
    string    传感器名称
  payload.item.collection_info.folders.traffic_light_info.[N].format
    string    数据格式
  payload.item.collection_info.folders.traffic_light_info.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.traffic_light_info.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.tag_record.[N].name
    string    传感器名称
  payload.item.collection_info.folders.tag_record.[N].format
    string    数据格式
  payload.item.collection_info.folders.tag_record.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.tag_record.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.planning_trajectory.[N].name
    string    传感器名称
  payload.item.collection_info.folders.planning_trajectory.[N].format
    string    数据格式
  payload.item.collection_info.folders.planning_trajectory.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.planning_trajectory.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.predicted_objects.[N].name
    string    传感器名称
  payload.item.collection_info.folders.predicted_objects.[N].format
    string    数据格式
  payload.item.collection_info.folders.predicted_objects.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.predicted_objects.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.control.[N].name
    string    传感器名称
  payload.item.collection_info.folders.control.[N].format
    string    数据格式
  payload.item.collection_info.folders.control.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.control.[N].size
    integer    数据量大小
  payload.item.collection_info.folders.routing_path.[N].name
    string    传感器名称
  payload.item.collection_info.folders.routing_path.[N].format
    string    数据格式
  payload.item.collection_info.folders.routing_path.[N].calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.routing_path.[N].size
    integer    数据量大小
  payload.item.collection_info.data_type
    integer    数据包类型
  payload.item.collection_info.map_id
    string    高精地图id
  payload.item.collection_info.preprocessor
    string    opendata转换算子信息(导入时未配置处理任务，此字段不返回)
  payload.item.collection_info.preprocessor.id
    integer    算子id
  payload.item.collection_info.preprocessor.resource_spec
    string    作业所需资源规格
  payload.item.collection_info.preprocessor.envs.[N].key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.collection_info.preprocessor.envs.[N].value
    string    环境变量值，配置环境变量时此项必填
  payload.item.collection_info.desensitization
    string    脱敏算子信息(导入时未配置处理任务，此字段不返回)
  payload.item.collection_info.desensitization.id
    integer    算子id
  payload.item.collection_info.desensitization.resource_spec
    string    作业所需资源规格
  payload.item.collection_info.desensitization.envs.[N].key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.collection_info.desensitization.envs.[N].value
    string    环境变量值，配置环境变量时此项必填
  payload.item.collection_info.project
    string    采集项目信息
  payload.item.collection_info.module
    string    采集模块信息
  payload.item.collection_info.videos.[N].name
    string    视频名字
  payload.item.collection_info.videos.[N].format
    string    视频格式
  payload.item.msg_code
    integer    数据包错误码(数据包非异常状态，此字段不会返回)
  payload.item.error_msg
    string    数据包错误信息(数据包非异常状态，此字段不会返回)
  payload.item.suggestion_msg
    string    数据包错误提示建议(数据包非异常状态，此字段不会返回)
  payload.item.tag_ids.[N]
    array<integer>    数据包标签列表
  payload.item.workspace_id
    string    工作空间id
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": {
      "collection_info": {
        "cardrive": {
          "car": {
            "calibration_id": 0,
            "vehicle_name": "string"
          },
          "collect_time": "string",
          "description": "string",
          "mode": "string",
          "route": "string",
          "segments": [
            "string"
          ],
          "speed": "string",
          "station": "string",
          "tags": [
            0
          ]
        },
        "data_type": 0,
        "desensitization": {
          "envs": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "id": 0,
          "resource_spec": "string"
        },
        "folders": {},
        "map_id": "string",
        "module": "string",
        "preprocessor": {
          "envs": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "id": 0,
          "resource_spec": "string"
        },
        "project": "string",
        "videos": [
          "string"
        ]
      },
      "create_at": 0,
      "data_source": "OBS(对象存储)",
      "data_type": "ROSBAG",
      "dcl_id": "string",
      "error_msg": "string",
      "id": "string",
      "msg_code": 0,
      "name": "string",
      "project_id": "string",
      "recycled_time": 0,
      "status": "CREATED(已创建)",
      "storage_size": 0,
      "suggestion_msg": "string",
      "tag_ids": [
        0
      ],
      "update_at": 0,
      "user_id": "string",
      "vehicle_id": 0,
      "workspace_id": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
