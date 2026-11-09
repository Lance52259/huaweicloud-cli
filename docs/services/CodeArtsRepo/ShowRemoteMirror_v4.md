# ShowRemoteMirror

获取仓库镜像详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/remote-mirror`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRemoteMirror/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    仓库镜像配置ID。
  repository_id
    integer    **参数解释：**
    仓库ID。
  update_status
    string    **参数解释：**
    同步状态。
  last_update_at
    string    **参数解释：**
    最近修改时间。
  url
    string    **参数解释：**
    镜像地址。
  last_successful_update_at
    string    **参数解释：**
    最近同步成功时间。
  number_of_failures
    integer    **参数解释：**
    同步失败次数。
  mirroring_enabled
    boolean    **参数解释：**
    开启定时同步。
  is_private
    boolean    **参数解释：**
    私有镜像。
  endpoint_uuid
    string    **参数解释：**
    拓展点uuid。
  last_error
    string    **参数解释：**
    最近失败信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_uuid": null,
  "id": 11887,
  "is_private": false,
  "last_error": "{\"msg\":\"exit status 128\",\"code\":\"7\"}",
  "last_successful_update_at": "2024-12-27T04:15:00+08:00",
  "last_update_at": "2024-12-27T18:52:21+08:00",
  "mirroring_enabled": false,
  "number_of_failures": 1,
  "repository_id": 2111985337,
  "update_status": "failed",
  "url": "https://example.com/foo/bar.git"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Repository Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
