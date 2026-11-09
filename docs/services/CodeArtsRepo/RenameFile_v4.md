# RenameFile

文件重命名

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/repository/rename-file`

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
  --branch_name
    required    string    body    **参数解释：**
    分支名
    **取值范围：**
    不涉及。
  --commit_message
    required    string    body    **参数解释：**
    提交信息
    **取值范围：**
    不涉及。
  --file_path
    required    string    body    **参数解释：**
    文件路径
    **取值范围：**
    不涉及。
  --previous_path
    required    string    body    **参数解释：**
    改名前地址
    **取值范围：**
    不涉及。
  --author_email
    optional    string    body    **参数解释：**
    作者邮箱
    **取值范围：**
    不涉及。
  --author_name
    optional    string    body    **参数解释：**
    作者名称
    **取值范围：**
    不涉及。
  --content
    optional    string    body    **参数解释：**
    文件内容（与infer_content字段不能同时为空）
    **取值范围：**
    不涉及。
  --encoding
    optional    string    body    **参数解释：**
    编码方式。
    **取值范围：**
    - text。
    - base64.
  --infer_content
    optional    boolean    body    **参数解释：**
    是否迁移内容（与content字段不能同时为空）
    **取值范围：**
    不涉及。
  --last_commit_id
    optional    string    body    **参数解释：**
    上次已知的文件提交ID。
    **取值范围：**
    不涉及。
  --start_branch
    optional    string    body    **参数解释：**
    基于分支名（即基于某分支，向其他分支进行推送）
    **取值范围：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo RenameFile/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo RenameFile/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "author_email": "string",
    "author_name": "string",
    "branch_name": "string",
    "commit_message": "string",
    "content": "string",
    "encoding": "string",
    "file_path": "string",
    "infer_content": true,
    "last_commit_id": "string",
    "previous_path": "string",
    "start_branch": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo RenameFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_path
    string    文件路径
  branch
    string    分支名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch": "master",
  "file_path": "123"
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
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
