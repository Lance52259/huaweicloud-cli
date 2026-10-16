# RunAddPicture

添加图片
将图片导入图片索引库，该图片可以是同一区域OBS桶内的图片或请求消息体里的图片，只有导入图片索引库的图片方可被搜索到。

> - 添加或搜索的图片存储在OBS的桶中时，需要对OBS的桶授权。在图像搜索服务管理控制台“实例管理”页面，单击实例操作列的“离线导入”，进入“离线导入”页面。选择存放数据的OBS桶，单击“授权”按钮，字体显示为灰色即完成OBS授权访问。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_name}}/image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_name
    required    string    path    实例名称。
  --path
    required    string    body    图片的URL路径，作为图片库中索引图片的ID，是必选参数。
    
    > - 当file字段不为空时，图片从file获取，path作为图片索引ID使用；当file字段不存在或者为空时，图片需要通过下载获取，此时path作为下载图片的地址（当前仅支持从华为云图像搜索服务所在区域的OBS下载图片），同时，path也作为图片索引ID。
  --file
    optional    string    body    图片文件Base64编码字符串，仅支持JPEG/JPG/PNG/BMP格式，图片最小边不小于100px，最大边不超过2048px。
  --tags
    optional    object    body    图片自定义标签。格式为key：value对，所有图片的key总数最多不超过10个，但是每个key对应的value不限制个数，例如：key为动物，对应的value可以是猫、狗、鸟等多个。
    
    标签名（key）添加方式：
      - 登录管理控制台，单击“创建实例”，自定义标签名。
    
      - 登录管理控制台，在“实例管理”页签，单击实例名称，进入“基础信息”页添加自定义标签。
```

## 请求示例

1. 执行 `hcloud ImageSearch RunAddPicture/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunAddPicture/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "file": "value",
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
hcloud ImageSearch RunAddPicture/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    调用成功时表示调用结果。  调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "Success"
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
