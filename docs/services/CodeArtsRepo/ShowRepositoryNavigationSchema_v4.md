# ShowRepositoryNavigationSchema

获取代码导航功能的模式信息，包括最近索引创建时间，做大统计的文件数量信息等

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/schema`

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
hcloud CodeArtsRepo ShowRepositoryNavigationSchema/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    结果标识。
    **约束限制：**
    不涉及。
  message
    string    **参数解释：**
    结果消息。
    **约束限制：**
    不涉及。
  schema.version
    string    **参数解释：**
    代码导航版本。
    **约束限制：**
    不涉及。
  schema.maximum_file_size
    integer    **参数解释：**
    支持的最大文件大小。
    **约束限制：**
    不涉及。
  schema.maximum_line_length
    integer    **参数解释：**
    支持的最大行数。
    **约束限制：**
    不涉及。
  schema.maximum_truncate_line
    integer    **参数解释：**
    每行支持的最大字符数，超过将截断。
    **约束限制：**
    不涉及。
  schema.create_at
    string    **参数解释：**
    索引创建时间。
    **约束限制：**
    不涉及。
  schema.update_at
    string    **参数解释：**
    索引更新时间。
    **约束限制：**
    不涉及。
  schema.rebuild_at
    string    **参数解释：**
    索引重建时间。
    **约束限制：**
    不涉及。
  schema.last_build_at
    string    **参数解释：**
    索引最近构建时间。
    **约束限制：**
    不涉及。
  schema.build_times
    integer    **参数解释：**
    索引构建次数。
    **约束限制：**
    不涉及。
  schema.query_times
    integer    **参数解释：**
    请求次数。
    **约束限制：**
    不涉及。
  schema.outline_times
    integer    **参数解释：**
    索引大纲请求次数。
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": "0",
  "schema": {
    "build_times": 0,
    "create_at": "2026-01-08T16:29:52+08:00",
    "last_build_at": "2026-01-08T16:29:52+08:00",
    "maximum_file_size": 358400,
    "maximum_line_length": 4096,
    "maximum_truncate_line": 1000,
    "outline_times": 0,
    "query_times": 0,
    "rebuild_at": "",
    "update_at": "",
    "version": "VERSION 1.5"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
