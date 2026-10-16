# UpdateFace

根据人脸ID（face_id）更新单张人脸信息。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`PUT 06 /v2/{{project_id}}/face-sets/{{face_set_name}}/faces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。FRS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。当前仅支持按需计费模式。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用FRS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用FRS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用FRS服务，账单的企业项目会被分类到"default"中。
  --face_set_name
    required    string    path    人脸库名称。
  --face_id
    required    string    body    人脸库ID，由系统内部生成的唯一ID。
  --external_fields
    optional    object    body    Json字符串不校验重复性，自定义字段的key值长度范围为[1,36]，string类型的value长度范围为[1,256]，具体参见[[自定义字段](https://support.huaweicloud.com/api-face/face_02_0012.html)](tag:hc)。[[自定义字段](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0012.html)](tag:hk)。这里是待修改的参数，external_image_id和external_fields至少选一个。
  --external_image_id
    optional    string    body    用户指定的图片外部ID，与当前图像绑定。用户没提供，系统会生成一个。该ID长度范围为1～36位，可以包含字母、数字、中划线或者下划线，不包含其他的特殊字符。
    这里是待修改的参数，external_image_id和external_fields至少选一个。
```

## 请求示例

1. 执行 `hcloud FRS UpdateFace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS UpdateFace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "external_fields": "value",
    "external_image_id": "value",
    "face_id": "value"
  },
  "path": {
    "face_set_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FRS UpdateFace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  face_number
    integer    更新的人脸数量。
    调用失败时无此字段。
  face_set_id
    string    人脸库ID。
    调用失败时无此字段。
  face_set_name
    string    人脸库名称。
    调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "face_number": 1,
  "face_set_id": "T785tx1N",
  "face_set_name": "test1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0303",
  "error_msg": "The face id is not exist, checkout your input."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
