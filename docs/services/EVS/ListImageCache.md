# ListImageCache

查询镜像缓存

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/image-caches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    string    query    可用区
  --image_id
    optional    string    query    镜像id
  --status
    optional    array<string>    query    状态
```

## 请求示例

1. 执行 `hcloud EVS ListImageCache --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListImageCache --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "image_id": "value",
    "status": [
      "value1"
    ]
  }
}
```

```bash
hcloud EVS ListImageCache --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_caches.[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_caches": [
    {
      "availability_zone_id": "AZ1",
      "created_at": "2019-12-31T07:59:54.994977",
      "id": "10dfab66-7f44-43a2-8892-44ac463a1e09",
      "image_id": "8e52e33d-1f2f-4d65-bd1f-c42cc420edc1",
      "project_id": "98843182482741e29f561de314c5cab9",
      "size": 20,
      "status": "creating",
      "updated_at": "2020-01-06T12:21:20.050190",
      "volume_type": "SATA"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
