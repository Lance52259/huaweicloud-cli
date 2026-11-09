# ListTags

获取标签列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/tags`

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
  --creator
    optional    string    query    **参数解释：**
    创建者，用户ID或者IamId。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序方式。
    **取值范围：**
    - name，名字。
    - created，创建时间。
    - updated，更新时间。
  --search
    optional    string    query    **参数解释：**
    搜索条件，按标签名称搜索。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --sort
    optional    string    query    **参数解释：**
    排序方式。
    **约束限制：**
    - asc，升序。
    - desc，降序。
  --view
    optional    string    query    **参数解释：**
    结果集展示内容。
    **取值范围：**
    - detail，返回标签的所有信息。
    - basic，返回标签的基本信息。
    - simple，返回标签的简单信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListTags/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTags/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "creator": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "view": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListTags/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    标签名称
  [N].message
    string    标签描述
  [N].target
    string    目标commit_id
  [N].gpgKey.gpg_name
    string    gpg名称
  [N].gpgKey.open_gpg_verified
    boolean    是否开启gpg认证
  [N].gpgKey.verification_status
    integer    gpg认证状态
  [N].gpgKey.gpg_primary_key_id
    string    gpg初始化id
  [N].gpgKey.gpg_nick_name
    string    gpg昵称
  [N].gpgKey.gpg_tenant_name
    string    gpg租户昵称
  [N].gpgKey.gpg_user_name
    string    gpg用户名称
  [N].can_delete
    boolean    是否可以被删除
  [N].can_read
    boolean    是否可以被查看
  [N].can_download
    boolean    是否可以被下载
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_delete": null,
  "can_download": null,
  "can_read": null,
  "default": true,
  "gpgKey": null,
  "name": "master",
  "target": "******"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.00401008",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
