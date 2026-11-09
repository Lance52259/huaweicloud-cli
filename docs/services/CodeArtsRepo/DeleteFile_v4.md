# DeleteFile

删除文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/repositories/{{repository_id}}/repository/file`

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
  --branch
    required    string    query    **参数解释：**
    分支名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --commit_message
    required    string    query    **参数解释：**
    删除描述。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --author_email
    optional    string    query    **参数解释：**
    作者邮箱。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --author_name
    optional    string    query    **参数解释：**
    作者名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo DeleteFile/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo DeleteFile/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "file_path": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo DeleteFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  status
    string    **参数解释：**
    状态码。
    - success，表示接口请求成功。
    - fail，表示接口请求失败。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
