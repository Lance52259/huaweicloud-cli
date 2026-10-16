# ExecuteGetFramsListByImagesId

获取指定图片可用的播报框列表

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/image-frames`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    query    图片id
  --limit
    optional    integer    query    分页限制数
  --offset
    optional    integer    query    偏移量，默认为零
```

## 请求示例

```bash
hcloud CBS ExecuteGetFramsListByImagesId --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_frames.[N]
    array<string>    播报框
  total
    integer    播报框总数
  offset
    integer    起始偏移量
  count
    integer    本次查询数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "image_frames": [
    {
      "frame_resolution_type": 0,
      "id": "gov_16vs9",
      "image_frame_position": {
        "left": {
          "x": 60,
          "y": 135
        },
        "right": {
          "x": 638,
          "y": 135
        }
      },
      "image_position": {
        "left": {
          "x": 120,
          "y": 202
        },
        "right": {
          "x": 698,
          "y": 202
        }
      },
      "resolution_type": 0,
      "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/gov_16vs9.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843971\u0026Signature=3CN%2FSSvJdf5zh7tjLo72HGlNe3Y%3D"
    },
    {
      "frame_resolution_type": 2,
      "id": "gov_3vs4",
      "image_frame_position": {
        "left": {
          "x": 265,
          "y": 0
        },
        "right": {
          "x": 745,
          "y": 0
        }
      },
      "image_position": {
        "left": {
          "x": 420,
          "y": 84
        },
        "right": {
          "x": 900,
          "y": 84
        }
      },
      "resolution_type": 0,
      "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/gov_3vs4.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843971\u0026Signature=U%2FsqIqkNz4Cn8HqgYvW4z9xkv2Y%3D"
    },
    {
      "frame_resolution_type": 1,
      "id": "gov_4vs3",
      "image_frame_position": {
        "left": {
          "x": 143,
          "y": 135
        },
        "right": {
          "x": 638,
          "y": 135
        }
      },
      "image_position": {
        "left": {
          "x": 300,
          "y": 202
        },
        "right": {
          "x": 795,
          "y": 202
        }
      },
      "resolution_type": 0,
      "url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/image_frame/gov_4vs3.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668843971\u0026Signature=cAdwvomE5oIJGzP0PKkcBFPBXCM%3D"
    }
  ],
  "offset": 0,
  "total": 3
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
