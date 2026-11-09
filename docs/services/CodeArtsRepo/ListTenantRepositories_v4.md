# ListTenantRepositories

租户下所有占用资源的仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/tenant/repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --created_after
    optional    string    query    **参数解释：**
    筛选在该时间之后创建的仓库。
  --created_before
    optional    string    query    **参数解释：**
    筛选在该时间之前创建的仓库。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --locked
    optional    boolean    query    **参数解释：**
    是否锁定。
    **约束限制：**
    不传是查询全部数据
    **取值范围：**
    - true，锁定的仓库。
    - false，未锁定的仓库。
  --member_number
    optional    integer    query    **参数解释：**
    成员数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --owner
    optional    string    query    **参数解释：**
    仓库所有者。
    **取值范围：**
    字符串长度不少于1，不超过128。
  --repository_name
    optional    string    query    **参数解释：**
    仓库名称。
    **取值范围：**
    字符串长度不少于1，不超过128。
  --sort
    optional    string    query    **参数解释：**
    结果集排序方式。
    **约束限制：**
    与sort_field搭配使用。
     **取值范围：**
    - asc，正序返回。
    - desc，倒序返回。
  --sort_field
    optional    string    query    **参数解释：**
    用作排序的字段。
    - owner，仓库所有者。
    - capacity，使用空间。
    - status，状态。
    - create_time，创建时间。
    - member_number，成员数量。
    - repository_name，仓库名称。
  --status
    optional    integer    query    **参数解释：**
    仓库状态。
    **取值范围：**
    - 0，正常。
    - 3，冻结。
    - 4，关闭。
    - 5，清理中。
    - 7，删除中。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListTenantRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTenantRepositories/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "created_after": "value",
    "created_before": "value",
    "limit": 1,
    "locked": true,
    "member_number": 1,
    "offset": 1,
    "owner": "value",
    "repository_name": "value",
    "sort": "value",
    "sort_field": "value",
    "status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListTenantRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].owner
    string    **参数解释：**
    仓库所有者。
    **取值范围：**
    字符串长度不少于1，不超过128。
  [N].capacity
    number    **参数解释：**
    仓库容量,单位:MB,保留2位小数。
    **取值范围：**
    不涉及。
  [N].status
    integer    **参数解释：**
    仓库状态。
    **取值范围：**
    - 0，正常。
    - 3，冻结。
    - 4，关闭。
    - 5，清理中。
    - 7，删除中。
  [N].moderation_result
    boolean    **参数解释：**
    内容审核结果。
    **取值范围：**
    true，审核通过。
    false，审核未通过。
  [N].create_time
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  [N].member_number
    integer    **参数解释：**
    成员数量。
    **取值范围：**
    不涉及。
  [N].repository_id
    integer    **参数解释：**
    仓库Id。
    **取值范围：**
    不涉及。
  [N].repository_name
    string    **参数解释：**
    仓库名。
    **取值范围：**
    不涉及。
  [N].project_name
    string    **参数解释：**
    项目名。
    **取值范围：**
    不涉及。
  [N].project_id
    string    **参数解释：**
    项目Id。
    **取值范围：**
    不涉及。
  [N].locked
    boolean    **参数解释：**
    是否锁定。
    **取值范围：**
    - true，是。
    - false，否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "capacity": 0.04,
    "create_time": "2025-09-23T16:05:39+08:00",
    "member_number": 22,
    "moderation_result": true,
    "owner": "CodeHub_beta_test",
    "project_id": "c1f7364751e0406b8d9a46f492cba662",
    "project_name": "lh_test",
    "repository_id": 2112046425,
    "repository_name": "ddddddddd",
    "status": 0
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
  "error_code": "DEV-23-50804",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
