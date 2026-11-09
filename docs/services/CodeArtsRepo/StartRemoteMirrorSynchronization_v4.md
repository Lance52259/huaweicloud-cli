# StartRemoteMirrorSynchronization

启动仓库镜像同步

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/remote-mirror`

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
  --endpoint_uuid
    optional    string    body    **参数解释：**
    拓展点uuid。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --force_fetch
    optional    boolean    body    **参数解释：**
    允许强制同步。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，强制同步。
    - false，不强制同步。
    **默认取值：**
    不涉及。
  --password
    optional    string    body    **参数解释：**
    密码(需要base64加密)。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及
  --username
    optional    string    body    **参数解释：**
    用户名(需要base64加密)。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint_uuid": "string",
    "force_fetch": true,
    "password": "string",
    "username": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jid
    string    **参数解释：**
    同步任务Id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jid": "09a56216-cb37-494c-b314-d88dc6c9ff57"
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
