# ListRepositoryWorkItems

获取仓库下工作项列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/work-items`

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
  --is_ipd
    required    boolean    query    **参数解释：**
    是否为IPD类型项目的工作项。
    **取值范围：**
    true/false
  --project_id
    required    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **取值范围：**
    字符串长度32。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --subject
    optional    string    query    **参数解释：**
    工作项标题搜索关键字。
    **取值范围：**
    字符串长度不少于1，不超过200。
  --target_branch
    optional    string    query    **参数解释：**
    合并请求的目标分支，如果要获取合并请求可关联的工作项列表，则需要传递该字段。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "is_ipd": true,
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "subject": "value",
    "target_branch": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    工作项ID。
  [N].subject
    string    **参数解释：**
    工作项标题。
  [N].sequence
    string    **参数解释：**
    工作项编号， scrum类型项目该值为空。
  [N].tracker.id
    string    **参数解释：**
    属性ID。
  [N].tracker.name
    string    **参数解释：**
    属性名称。
  [N].status.id
    string    **参数解释：**
    属性ID。
  [N].status.name
    string    **参数解释：**
    属性名称。
  [N].priority.id
    string    **参数解释：**
    属性ID。
  [N].priority.name
    string    **参数解释：**
    属性名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "1096177668293902337",
    "priority": {
      "id": "2",
      "name": "中"
    },
    "sequence": "IR20250211809298",
    "status": {
      "id": "1",
      "name": "新建"
    },
    "subject": "2",
    "tracker": {
      "id": "7",
      "name": "Story"
    }
  }
]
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
