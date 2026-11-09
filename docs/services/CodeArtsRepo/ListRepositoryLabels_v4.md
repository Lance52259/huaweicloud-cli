# ListRepositoryLabels

获取仓库标签列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/labels`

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
  --include_expired
    optional    boolean    query    **参数解释：**
    是否包含失效的标签。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，包含。
    - false，不包含。
    **默认取值：**
    true
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    查询关键字，可模糊匹配标签名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sort
    optional    string    query    **参数解释：**
     排序。
    **约束限制：**
    不涉及。
    **取值范围：**
    - name_asc，按标签名升序。
    - name_desc，按标签名降序。
    - created_asc，按标签创建时间升序。
    - created_desc，按标签创建时间降序。
    - updated_asc，按标签更新时间升序。
    - updated_desc，按标签更新时间降序。
    **默认取值：**
    name_asc
  --view
    optional    string    query    **参数解释：**
    结果集属性，根据给定的参数返回不同的结果。
    **约束限制：**
    不涉及。
    **取值范围：**
    - simple，返回简略信息。
    - basic，返回基本信息。
    - detail，返回详细信息。
    **默认取值：**
    basic
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryLabels/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryLabels/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "include_expired": true,
    "limit": 1,
    "offset": 1,
    "search": "value",
    "sort": "value",
    "view": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryLabels/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    标签列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "color": "#6BC950",
    "description": "",
    "expires_at": "2025-06-10T00:00:00Z",
    "id": 115,
    "is_expired": true,
    "is_repository_label": true,
    "name": "bug",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
