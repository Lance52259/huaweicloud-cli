# ShowRepositoryNavigationSchema

获取代码导航功能的模式信息，包括最近索引创建时间，做大统计的文件数量信息等

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/nav/schema`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
    "type": "string",
    "update_at": "",
    "version": "VERSION 1.5"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
