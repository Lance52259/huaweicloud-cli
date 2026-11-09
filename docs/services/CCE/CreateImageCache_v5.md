# CreateImageCache

创建镜像缓存。创建过程会在指定集群中启动临时Pod进行镜像缓存构建，创建镜像缓存后，可在负载创建时通过使用镜像缓存功能大幅减少下载容器镜像的耗时，实现容器的快速启动。单租户创建镜像缓存数量上限为50。

- 云服务：CCE（CCE）
- 接口版本：v5
- 请求方式：`POST /v5/imagecaches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --building_config.cluster
    required    string    body    **参数解释：**
    构建镜像缓存所启动的临时Pod所在的Autopilot集群的UID。
    **约束限制：**
    要求使用的Autopilot集群版本为v1.28.8-r0或v1.31.4-r0以上版本。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --images.[N]
    required    array<string>    body    **参数解释：**
    缓存的容器镜像名称，使用时镜像名称需与Pod中的Spec.Containers[*].Image字段值保持一致。
    **约束限制：**
    不涉及
    **取值范围：**
    容器镜像名，最长1024位。
    **默认取值：**
    不涉及
  --name
    required    string    body    **参数解释：**
    镜像缓存名称。
    **约束限制：**
    不涉及
    **取值范围：**
    以小写字母开头，由小写字母、数字、中划线(-)组成，长度范围1-128位，且不能以中划线(-)结尾。镜像缓存名称不可重复。
    **默认取值：**
    不涉及
  --building_config.image_pull_secrets.[N]
    optional    array<string>    body    **参数解释：**
    下载缓存镜像的访问凭证，为构建集群下kubernetes.io/dockerconfigjson type类型秘钥，格式为"{secretNamespace}:{secretName}"。
    **约束限制：**
    不涉及
    **取值范围：**
    为构建集群下kubernetes.io/dockerconfigjson type类型秘钥，格式为"{secretNamespace}:{secretName}"。
    示例："default:default-secret"。
    **默认取值：**
    不涉及
  --image_cache_size
    optional    integer    body    **参数解释：**
    镜像缓存后端对应的存储盘大小，单位GiB。缓存对象为解压后的镜像文件，建议镜像缓存大小不低于该缓存中所有容器镜像大小总和的3倍。
    **约束限制：**
    不涉及
    **取值范围：**
    [20-400]
    **默认取值：**
    20
  --retention_days
    optional    integer    body    **参数解释：**
    镜像缓存有效的天数,不设置或值为0表示永久有效。镜像缓存到达有效期后自动过期并删除。
    **约束限制：**
    不涉及
    **取值范围：**
    [0-10000]
    **默认取值：**
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCE CreateImageCache/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateImageCache/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "building_config": {
      "cluster": "8b3b4b2d-e39d-11ef-a9ac-0255ac100113",
      "image_pull_secrets": [
        {}
      ]
    },
    "image_cache_size": 25,
    "images": [
      {}
    ],
    "name": "test-imagecache1",
    "retention_days": 7
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE CreateImageCache/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "image_cache": {
    "building_config": {
      "cluster": "8b3b4b2d-e39d-11ef-a9ac-0255ac100113",
      "image_pull_secrets": [
        "default:default-secret",
        "test:my-secret"
      ]
    },
    "created_at": "2024-11-25 06:32:34.923248 +0000 UTC",
    "id": "c271e39e-1a6e-4d3d-8fa8-2a36329c68d2",
    "image_cache_size": 25,
    "images": [
      "swr.region.com/test/nginx:v1",
      "busybox:latest"
    ],
    "name": "test-imagecache1",
    "retention_days": 7,
    "status": "Creating"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
