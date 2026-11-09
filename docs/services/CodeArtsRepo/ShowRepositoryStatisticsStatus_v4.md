# ShowRepositoryStatisticsStatus

获取仓库统计任务状态

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/statistics-status`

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
hcloud CodeArtsRepo ShowRepositoryStatisticsStatus/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  can_statistics
    boolean    **参数解释：**
    是否能被统计。
    **取值范围：**
    - true，可以被统计。
    - false，不可被统计。
  reason
    integer    **参数解释：**
    是否能被统计。
    **取值范围：**
    - 0，表示用户次数和仓库次数都没用完。
    - 1，表示仓库次数用完。
    - 2，表示用户次数用完。
    - 3, 表示仓库次数和用户次数都用完
  event.id
    integer    **参数解释：**
    统计ID。
    **默认取值：**
    不涉及。
  event.user_id
    integer    **参数解释：**
    用户ID。
    **默认取值：**
    不涉及。
  event.project_id
    integer    **参数解释：**
    仓库ID。
    **默认取值：**
    不涉及。
  event.branch
    string    **参数解释：**
    分支名。
    **取值范围：**
    最小1个字节，最大200字节
    **默认取值：**
    不涉及。
  event.status
    string    **参数解释：**
    统计状态。
    **默认取值：**
    0
  event.stat_date
    string    **参数解释：**
    统计时间。
  event.created_at
    string    **参数解释：**
    统计创建时间。
  event.updated_at
    string    **参数解释：**
    统计更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_statistics": false,
  "event": {
    "branch": "branch_bb453f4359fc",
    "created_at": "2025-06-04T16:14:29+08:00",
    "id": 0,
    "project_id": 0,
    "stat_date": "20250604",
    "status": "status_6a687650fc63",
    "updated_at": "2025-06-04T16:14:29+08:00",
    "user_id": 0
  },
  "reason": 0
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
