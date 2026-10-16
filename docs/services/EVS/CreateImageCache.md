# CreateImageCache

创建镜像的缓存

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image-caches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud EVS CreateImageCache --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    创建时间
  updated_at
    string    更新时间
  id
    string    镜像缓存的id
  size
    integer    镜像缓存的大小
  status
    string    镜像缓存的状态
  availability_zone_id
    string    可用区
  volume_type
    string    云硬盘类型
  project_id
    string    租户id
  image_id
    string    镜像id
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
