# CopyImageCrossRegion

该接口为扩展接口，用户在一个区域制作的私有镜像，可以通过跨Region复制镜像将镜像复制到其他区域，在其他区域发放相同类型的云服务器，帮助用户实现区域间的业务迁移。
该接口为异步接口，返回job_id说明任务下发成功，查询异步任务状态，如果是success说明任务执行成功，如果是failed说明任务执行失败。
如何查询异步任务，请参见异步任务进度查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v1/cloudimages/{{image_id}}/cross_region_copy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像ID
  --agency_name
    required    string    body    IMS服务委托名称。
  --name
    required    string    body    镜像名称
  --project_name
    required    string    body    目的区域的项目名称。
  --region
    required    string    body    目的区域的Region ID。
  --description
    optional    string    body    镜像描述信息。支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。默认为空。
  --vault_id
    optional    string    body    存储库ID。如果是整机镜像，则在跨Region复制镜像时，为必选参数，需传入该值。
```

## 请求示例

1. 执行 `hcloud IMS CopyImageCrossRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CopyImageCrossRegion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "description": "value",
    "name": "value",
    "project_name": "value",
    "region": "value",
    "vault_id": "value"
  },
  "path": {
    "image_id": "value"
  }
}
```

```bash
hcloud IMS CopyImageCrossRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
