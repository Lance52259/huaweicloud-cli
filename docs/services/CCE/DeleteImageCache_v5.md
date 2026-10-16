# DeleteImageCache

删除镜像缓存

- 云服务：CCE（CCE）
- 接口版本：v5
- 请求方式：`DELETE /v5/imagecaches/{{image_cache_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_cache_id
    required    string    path    **参数解释：**
    镜像缓存ID。
    **约束限制：**
    不涉及
    **取值范围：**
    镜像缓存ID。
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CCE DeleteImageCache/v5 --cli-profile=profileName --image_cache_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  image_cache.name
    string    镜像缓存名称。
  image_cache.id
    string    镜像缓存ID。
  image_cache.created_at
    string    镜像缓存创建时间戳。
  image_cache.images.[N]
    array<string>    镜像缓存中的容器镜像列表。
  image_cache.image_cache_size
    integer    镜像缓存后端对应的存储盘大小，单位GiB。
  image_cache.retention_days
    integer    **参数解释：**
    镜像缓存有效的天数,不设置或值为0表示永久有效。镜像缓存到达有效期后自动过期并删除。
    **约束限制：**
    不涉及
    **取值范围：**
    [0-10000]
    **默认取值：**
    0
  image_cache.building_config.cluster
    string    **参数解释：**
    构建镜像缓存所启动的临时Pod所在的Autopilot集群的UID。
    **约束限制：**
    要求使用的Autopilot集群版本为v1.28.8-r0或v1.31.4-r0以上版本。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  image_cache.building_config.image_pull_secrets.[N]
    array<string>    **参数解释：**
    下载缓存镜像的访问凭证，为构建集群下kubernetes.io/dockerconfigjson type类型秘钥，格式为"{secretNamespace}:{secretName}"。
    **约束限制：**
    不涉及
    **取值范围：**
    为构建集群下kubernetes.io/dockerconfigjson type类型秘钥，格式为"{secretNamespace}:{secretName}"。
    示例："default:default-secret"。
    **默认取值：**
    不涉及
  image_cache.status
    string    **参数解释：**
    镜像缓存的状态。
    **约束限制：**
    不涉及
    **取值范围：**
    - Available： 可用状态，表示当前镜像缓存正常可用。
    - Unavailable：不可用，表示镜像缓存状态异常或过期，不可使用。
    - Creating：创建中，表示镜像缓存正在创建中。
    - Deleting：删除中，表示镜像缓存正在删除中。
    - Failed：创建失败，表示镜像缓存创建失败。
    **默认取值：**
    不涉及
  image_cache.message
    string    镜像缓存创建失败或异常的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "image_cache": {
    "building_config": {
      "cluster": "c271e39f-1a6e-4d3d-8fa8-2a36329c68d2",
      "image_pull_secrets": [
        "default:secret1",
        "default:secret2",
        "kube-system:secret3"
      ]
    },
    "created_at": "2024-11-25 06:32:34.923248 +0000 UTC",
    "id": "c271e39e-1a6e-4d3d-8fa8-2a36329c68d2",
    "image_cache_size": 25,
    "images": [
      "centos:latest",
      "busybox:latest"
    ],
    "name": "test-imagecache",
    "retention_days": 7,
    "status": "Deleting"
  }
}
```
### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
