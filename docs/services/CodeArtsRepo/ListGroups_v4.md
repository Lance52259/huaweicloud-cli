# ListGroups

获取代码组列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --all_available
    optional    boolean    query    **参数解释：**
    所有可用的代码组。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段，name 名称 path 路径 id 唯一标识 created_at 创建时间 updated_at 更新时间
  --owned
    optional    boolean    query    **参数解释：**
  --search
    optional    string    query    **参数解释：**
    检索内容
  --sort
    optional    string    query    **参数解释：**
    排序顺序 asc顺序 desc逆序
  --starred
    optional    boolean    query    **参数解释：**
    是否关注。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListGroups/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroups/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "all_available": true,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "owned": true,
    "search": "value",
    "sort": "value",
    "starred": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "ancestor_ids": [
      2111921555
    ],
    "ancestor_names": [
      "te"
    ],
    "created_at": "2025-06-20T22:32:56+08:00",
    "description": null,
    "develop_mode": "normal",
    "full_name": "te",
    "full_path": "te",
    "id": 2111921555,
    "item_type": "Group",
    "last_owner": true,
    "lfs_enabled": true,
    "members": 2,
    "my_role": {
      "access_level": 50,
      "created_at": "2025-06-20T22:32:56+08:00",
      "id": 1084102,
      "is_group_creator": 1,
      "is_project_admin": 1,
      "is_repo_creator": 0,
      "notification_level": 3,
      "role_namecn": "项目管理员",
      "role_namen": "project_admin",
      "role_show_flag": 6,
      "source_id": 2111921555,
      "source_type": "Namespace",
      "updated_at": "2025-06-20T22:32:56+08:00",
      "user_id": 7574
    },
    "name": "te",
    "parent_id": 2111919908,
    "path": "te",
    "project_count": 0,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "project_name": "Scrum_ltest_sync",
    "roles": [
      {
        "role_chinese_name": "项目经理",
        "role_id": "0216124c276042859cc6124e468a0438",
        "role_name": "Project manager"
      }
    ],
    "starred": false,
    "sub_group_count": 0,
    "visibility": "public",
    "web_url": null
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
