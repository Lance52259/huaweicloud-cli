# RunSearchPicture

从图片索引库中搜索相似图片。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_name}}/image/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_name
    required    string    path    实例名称。
  --box.height
    optional    integer    body    区域的高度，单位：像素。
  --box.width
    optional    integer    body    区域的宽度，单位：像素。
  --box.x
    optional    integer    body    区域中x坐标的最小值，单位：像素。
  --box.y
    optional    integer    body    区域中y坐标的最小值，单位：像素。
  --file
    optional    string    body    图片文件Base64编码字符串，仅支持JPEG/JPG/PNG/BMP格式，图片最小边不小于100px，最大边不超过2048px。该参数与path二选一，如果两个参数都存在，则以file为主。
  --is_crop
    optional    boolean    body    是否用图片中指定区域（参数box）进行搜索。默认为false，该参数目前仅对某些特定模型有效，其他模型暂不支持目标检测。 - true：用图片中指定区域（参数box）进行搜索。 - false：用全图进行搜索。
  --limit
    optional    integer    body    返回被检索图像的数量，取值为1~100的整数，默认为10。
  --offset
    optional    integer    body    偏移量，指定搜索结果返回起始位置，取值为大于或等于0的整数，默认为0。
  --path
    optional    string    body    图片的URL路径，图片库中的图片索引ID。该参数与file二选一，如果两个参数都存在，则以file为主。
  --tags
    optional    object    body    图片自定义标签，最多不超过10个，格式为key：value对。 标签名（key）添加方式：
      - 登录管理控制台，单击“创建实例”，自定义标签名。
      - 登录管理控制台，在“实例管理”页签，单击实例名称，进入“基础信息”页添加自定义标签。 使用图片标签搜索时该参数必选。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunSearchPicture/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunSearchPicture/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "box": {
      "height": 1,
      "width": 1,
      "x": 1,
      "y": 1
    },
    "file": "value",
    "is_crop": true,
    "limit": 1,
    "offset": 1,
    "path": "value",
    "tags": "value"
  },
  "path": {
    "instance_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ImageSearch RunSearchPicture/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    搜索结果总数。
  result.[N].path
    string    被搜索图片的路径。
  result.[N].sim
    number    查询图片和被搜索图片的相似度，值越接近1表示越相似。
  result.[N].tags
    object    自定义的标签名称和标签内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "result": [
    {
      "path": "https://BucketName.obs.myhuaweicloud.com/CBL025106G/CBL025106G_2.JPG",
      "sim": 0.51263,
      "tags": {
        "test-tags": "test-image"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.0003",
  "error_msg": "Arguments of path can not be null."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
