# GetPackageById

获取数据包详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/packages/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.item
    string    数据包详细信息
  payload.item.collection_info
    string    数据包收集信息(数据转换算子运行失败，此字段不会返回)
  payload.item.collection_info.cardrive
    string    车辆信息
  payload.item.collection_info.cardrive.car
    string    采集车信息
  payload.item.collection_info.cardrive.car.calibration_id
    integer    标定id(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.car.vehicle_name
    string    车辆名称
  payload.item.collection_info.cardrive.collect_time
    string    数据包采集时间
  payload.item.collection_info.cardrive.description
    string    数据包描述信息(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.mode
    string    数据包采集模式(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.route
    string    数据包采集路线(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.segments
    array    数据包场景片段列表(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.segments.tags
    array    场景片段标签列表
  payload.item.collection_info.cardrive.segments.time
    string    场景片段时间段
  payload.item.collection_info.cardrive.speed
    string    数据包采集时车辆速速(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.station
    string    数据包采集站点(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.cardrive.tags
    array    数据包标签列表(数据包yaml中没有填写此项，此项不会返回)
  payload.item.collection_info.data_type
    integer    数据包类型
  payload.item.collection_info.desensitization
    string    脱敏算子信息(导入时未配置处理任务，此字段不返回)
  payload.item.collection_info.desensitization.envs
    array    环境变量(没有配置环境变量，则此项不返回)
  payload.item.collection_info.desensitization.envs.key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.collection_info.desensitization.envs.value
    string    环境变量值，配置环境变量时此项必填
  payload.item.collection_info.desensitization.id
    integer    算子id
  payload.item.collection_info.desensitization.resource_spec
    string    作业所需资源规格
  payload.item.collection_info.folders
    string    传感器信息
  payload.item.collection_info.folders.camera
    array    摄像头信息
  payload.item.collection_info.folders.camera.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.camera.format
    string    数据格式
  payload.item.collection_info.folders.camera.name
    string    传感器名称
  payload.item.collection_info.folders.camera.size
    integer    数据量大小
  payload.item.collection_info.folders.control
    array    车辆控制信息
  payload.item.collection_info.folders.control.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.control.format
    string    数据格式
  payload.item.collection_info.folders.control.name
    string    传感器名称
  payload.item.collection_info.folders.control.size
    integer    数据量大小
  payload.item.collection_info.folders.ego_tf
    array    自车坐标和姿态
  payload.item.collection_info.folders.ego_tf.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.ego_tf.format
    string    数据格式
  payload.item.collection_info.folders.ego_tf.name
    string    传感器名称
  payload.item.collection_info.folders.ego_tf.size
    integer    数据量大小
  payload.item.collection_info.folders.gnss
    array    车辆定位
  payload.item.collection_info.folders.gnss.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.gnss.format
    string    数据格式
  payload.item.collection_info.folders.gnss.name
    string    传感器名称
  payload.item.collection_info.folders.gnss.size
    integer    数据量大小
  payload.item.collection_info.folders.lidar
    array    激光雷达信息
  payload.item.collection_info.folders.lidar.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.lidar.format
    string    数据格式
  payload.item.collection_info.folders.lidar.name
    string    传感器名称
  payload.item.collection_info.folders.lidar.size
    integer    数据量大小
  payload.item.collection_info.folders.object_array_vision
    array    感知数据
  payload.item.collection_info.folders.object_array_vision.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.object_array_vision.format
    string    数据格式
  payload.item.collection_info.folders.object_array_vision.name
    string    传感器名称
  payload.item.collection_info.folders.object_array_vision.size
    integer    数据量大小
  payload.item.collection_info.folders.planning_trajectory
    array    规划路径
  payload.item.collection_info.folders.planning_trajectory.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.planning_trajectory.format
    string    数据格式
  payload.item.collection_info.folders.planning_trajectory.name
    string    传感器名称
  payload.item.collection_info.folders.planning_trajectory.size
    integer    数据量大小
  payload.item.collection_info.folders.predicted_objects
    array    感知目标预测路径
  payload.item.collection_info.folders.predicted_objects.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.predicted_objects.format
    string    数据格式
  payload.item.collection_info.folders.predicted_objects.name
    string    传感器名称
  payload.item.collection_info.folders.predicted_objects.size
    integer    数据量大小
  payload.item.collection_info.folders.radar
    array    毫米波雷达信息
  payload.item.collection_info.folders.radar.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.radar.format
    string    数据格式
  payload.item.collection_info.folders.radar.name
    string    传感器名称
  payload.item.collection_info.folders.radar.size
    integer    数据量大小
  payload.item.collection_info.folders.routing_path
    array    全局规划路径
  payload.item.collection_info.folders.routing_path.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.routing_path.format
    string    数据格式
  payload.item.collection_info.folders.routing_path.name
    string    传感器名称
  payload.item.collection_info.folders.routing_path.size
    integer    数据量大小
  payload.item.collection_info.folders.tag_record
    array    标签数据
  payload.item.collection_info.folders.tag_record.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.tag_record.format
    string    数据格式
  payload.item.collection_info.folders.tag_record.name
    string    传感器名称
  payload.item.collection_info.folders.tag_record.size
    integer    数据量大小
  payload.item.collection_info.folders.traffic_light_info
    array    交通灯信息
  payload.item.collection_info.folders.traffic_light_info.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.traffic_light_info.format
    string    数据格式
  payload.item.collection_info.folders.traffic_light_info.name
    string    传感器名称
  payload.item.collection_info.folders.traffic_light_info.size
    integer    数据量大小
  payload.item.collection_info.folders.vehicle
    array    车辆底盘信息
  payload.item.collection_info.folders.vehicle.calibration_item_id
    integer    标定信息(若传感器无标定信息，则此项不会返回)
  payload.item.collection_info.folders.vehicle.format
    string    数据格式
  payload.item.collection_info.folders.vehicle.name
    string    传感器名称
  payload.item.collection_info.folders.vehicle.size
    integer    数据量大小
  payload.item.collection_info.map_id
    string    高精地图id
  payload.item.collection_info.module
    string    采集模块信息
  payload.item.collection_info.preprocessor
    string    opendata转换算子信息(导入时未配置处理任务，此字段不返回)
  payload.item.collection_info.preprocessor.envs
    array    环境变量(没有配置环境变量，则此项不返回)
  payload.item.collection_info.preprocessor.envs.key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.collection_info.preprocessor.envs.value
    string    环境变量值，配置环境变量时此项必填
  payload.item.collection_info.preprocessor.id
    integer    算子id
  payload.item.collection_info.preprocessor.resource_spec
    string    作业所需资源规格
  payload.item.collection_info.project
    string    采集项目信息
  payload.item.collection_info.videos
    array    视频列表
  payload.item.collection_info.videos.format
    string    视频格式
  payload.item.collection_info.videos.name
    string    视频名字
  payload.item.create_at
    integer    数据包创建时间，UTC标准时间毫秒时间戳
  payload.item.data_source
    string    传输方式
  payload.item.data_type
    string    数据包类型
  payload.item.dcl_id
    string    导入任务id
  payload.item.error_msg
    string    数据包错误信息(数据包非异常状态，此字段不会返回)
  payload.item.id
    string    数据包id
  payload.item.msg_code
    integer    数据包错误码(数据包非异常状态，此字段不会返回)
  payload.item.name
    string    数据包名称
  payload.item.project_id
    string    项目id
  payload.item.recycled_time
    integer    数据包放入回收站时间，UTC标准时间毫秒时间戳(若数据包没有放入回收站，则没有此字段)
  payload.item.status
    string    数据包状态
  payload.item.storage_size
    integer    数据包大小
  payload.item.suggestion_msg
    string    数据包错误提示建议(数据包非异常状态，此字段不会返回)
  payload.item.tag_ids
    array    数据包标签列表
  payload.item.update_at
    integer    数据包更新时间，UTC标准时间毫秒时间戳
  payload.item.user_id
    string    用户id
  payload.item.vehicle_id
    integer    车辆id(数据包导入失败，此字段不会返回)
  payload.item.workspace_id
    string    工作空间id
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
            {
              "tags": [
                "string"
              ],
              "time": "string"
            }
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
        "folders": {
          "camera": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "control": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "ego_tf": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "gnss": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "lidar": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "object_array_vision": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "planning_trajectory": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "predicted_objects": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "radar": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "routing_path": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "tag_record": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "traffic_light_info": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ],
          "vehicle": [
            {
              "calibration_item_id": 0,
              "format": "string",
              "name": "string",
              "size": 0
            }
          ]
        },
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
          {
            "format": "string",
            "name": "string"
          }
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
