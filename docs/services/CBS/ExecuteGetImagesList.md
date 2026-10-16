# ExecuteGetImagesList

获取图片列表

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    范围：大于等于1
    默认：10
  --offset
    required    integer    query    范围：大于等于0
    默认值：0
  --resolution_type
    required    integer    query    横竖屏模式
    0：横屏（默认）
    1：竖屏
  --type
    required    integer    query    默认0
    0：用户背景
    1：系统背景
    2：用户图标
```

## 请求示例

1. 执行 `hcloud CBS ExecuteGetImagesList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteGetImagesList --skeleton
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
    "resolution_type": 1,
    "type": 1
  }
}
```

```bash
hcloud CBS ExecuteGetImagesList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota
    integer    配额
  total
    integer    总数
  offset
    integer    偏移
  count
    integer    返回数量
  images.[N]
    array<string>    图片列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 5,
  "images": [
    {
      "create_time": "2022-01-10T12:04:38Z",
      "id": "94e06659-75f6-461a-abb5-be83bc95a58a",
      "image_frame": {
        "id": "white",
        "image_frame_position": {
          "left": {
            "x": 200,
            "y": 200
          },
          "right": {
            "x": 808,
            "y": 200
          }
        },
        "image_position": {
          "left": {
            "x": 282,
            "y": 278
          },
          "right": {
            "x": 890,
            "y": 278
          }
        },
        "resolution_type": 0,
        "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/white.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=JyJoYuGZk0P91ypvgBVrPCs8PVY%3D"
      },
      "image_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/background/white.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=whoXDnV30FmB2rJIZhOL2RMgysA%3D",
      "name": "纯白",
      "resolution_type": 0,
      "type": 1,
      "update_time": "2022-01-10T12:04:38Z"
    },
    {
      "create_time": "2022-06-21T12:04:38Z",
      "id": "14e04559-75f6-365a-eru5-553frg334443",
      "image_frame": {
        "frame_resolution_type": 0,
        "id": "broadcast",
        "image_frame_position": {
          "left": {
            "x": 200,
            "y": 290
          },
          "right": {
            "x": 882,
            "y": 290
          }
        },
        "image_position": {
          "left": {
            "x": 244,
            "y": 327
          },
          "right": {
            "x": 926,
            "y": 327
          }
        },
        "resolution_type": 0,
        "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/broadcast.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668823706\u0026Signature=mrhFJkHtd0hpzgaq7H9tFXx%2B7LQ%3D"
      },
      "image_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/background/%E6%96%B0%E9%97%BB%E8%83%8C%E6%99%AF.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=HXZNFmIsG4mwM5u7Wrf%2FK7LsBfQ%3D",
      "name": "新闻",
      "resolution_type": 0,
      "type": 1,
      "update_time": "2022-06-21T12:04:38Z"
    },
    {
      "create_time": "2022-06-21T12:04:38Z",
      "id": "14e04559-75f6-461a-abb5-b23frg95a583",
      "image_frame": {
        "frame_resolution_type": 0,
        "id": "broadcast",
        "image_frame_position": {
          "left": {
            "x": 200,
            "y": 290
          },
          "right": {
            "x": 882,
            "y": 290
          }
        },
        "image_position": {
          "left": {
            "x": 244,
            "y": 327
          },
          "right": {
            "x": 926,
            "y": 327
          }
        },
        "resolution_type": 0,
        "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/broadcast.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668823706\u0026Signature=mrhFJkHtd0hpzgaq7H9tFXx%2B7LQ%3D"
      },
      "image_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/background/%E6%95%99%E8%82%B2%E8%83%8C%E6%99%AF.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=o2SxR%2F7dZtLVLEaeLde08W8NNK0%3D",
      "name": "教育",
      "resolution_type": 0,
      "type": 1,
      "update_time": "2022-06-21T12:04:38Z"
    },
    {
      "create_time": "2022-06-21T12:04:38Z",
      "id": "14e04559-75f6-461a-abb5-be83bc95a583",
      "image_frame": {
        "frame_resolution_type": 0,
        "id": "broadcast",
        "image_frame_position": {
          "left": {
            "x": 200,
            "y": 290
          },
          "right": {
            "x": 882,
            "y": 290
          }
        },
        "image_position": {
          "left": {
            "x": 244,
            "y": 327
          },
          "right": {
            "x": 926,
            "y": 327
          }
        },
        "resolution_type": 0,
        "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/broadcast.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668823706\u0026Signature=mrhFJkHtd0hpzgaq7H9tFXx%2B7LQ%3D"
      },
      "image_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/background/%E9%87%91%E8%9E%8D.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=7EqMUbLjTRye8DQUCsvfGo%2F1HIA%3D",
      "name": "金融",
      "resolution_type": 0,
      "type": 1,
      "update_time": "2022-06-21T12:04:38Z"
    },
    {
      "create_time": "2022-06-21T12:04:38Z",
      "id": "14e04559-75f6-461a-abc5-b23frg95a583",
      "image_frame": {
        "frame_resolution_type": 0,
        "id": "broadcast",
        "image_frame_position": {
          "left": {
            "x": 200,
            "y": 290
          },
          "right": {
            "x": 882,
            "y": 290
          }
        },
        "image_position": {
          "left": {
            "x": 244,
            "y": 327
          },
          "right": {
            "x": 926,
            "y": 327
          }
        },
        "resolution_type": 0,
        "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/broadcast.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668823706\u0026Signature=mrhFJkHtd0hpzgaq7H9tFXx%2B7LQ%3D"
      },
      "image_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/background/%E5%85%9A%E6%94%BF%E8%83%8C%E6%99%AF.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843300\u0026Signature=82YTgaPnehyH40f%2FC8pSaj4JZQk%3D",
      "name": "党政",
      "resolution_type": 0,
      "type": 1,
      "update_time": "2022-06-21T12:04:38Z"
    }
  ],
  "offset": 0,
  "quota": 100,
  "total": 9
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0003",
  "error_msg": "This resource Id:[33dbe0e2-bb9b-4efc-a420-34acd78a5bb6] does not exist."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CBS.0004",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
