# ShowUserRefPermission

获取CR仓库用户分支或标签级权限

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/user-ref-permission`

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
  --target_ref
    required    string    query    **参数解释：**
    分支或者标签名称。
     **约束限制：**
    不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾，分支以refs/head/开头，标签以refs/tag/开头
     **取值范围：**
    字符串长度不少于1，不超过210。
    **默认取值：**
    不涉及。
  --action
    optional    string    query    **参数解释：**
    动作类型，可用于查询指定动作的权限
    - read，查看
    - review，检视
    - approval, 审核
    - create-change，创建变更请求
    - merge，合并变更请求
    - create-delete，创建/删除分支
    - push, 推送
  --change_request_iid
    optional    integer    query    **参数解释：**
    变更请求在仓库内部的ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowUserRefPermission/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowUserRefPermission/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "action": "value",
    "change_request_iid": 1,
    "target_ref": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowUserRefPermission/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  read.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  read.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  review.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  review.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  approval.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  approval.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  create_change.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  create_change.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  merge.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  merge.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  create_delete.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  create_delete.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
  push.has_permission
    boolean    **参数解释：**
    是否有权限。
    **取值范围：**
    true：有权限，false：没权限
  push.is_protect
    boolean    **参数解释：**
    是否保护分支。
    **取值范围：**
    true：是保护分支，false：非保护分支
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approval": {
    "has_permission": true,
    "is_protect": false
  },
  "create_change": {
    "has_permission": true,
    "is_protect": false
  },
  "create_delete": {
    "has_permission": true,
    "is_protect": false
  },
  "merge": {
    "has_permission": true,
    "is_protect": false
  },
  "push": {
    "has_permission": true,
    "is_protect": false
  },
  "read": {
    "has_permission": true,
    "is_protect": false
  },
  "review": {
    "has_permission": true,
    "is_protect": false
  }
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
