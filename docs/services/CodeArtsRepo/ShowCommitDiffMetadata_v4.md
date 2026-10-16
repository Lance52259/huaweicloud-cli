# ShowCommitDiffMetadata

获取commit引入的文件变更元数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commits/diff-metadata`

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
  --sha
    required    string    query    **参数解释：**
    分支名、tag名、提交ID。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowCommitDiffMetadata/v4 --cli-profile=profileName --repository_id=1 --sha=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": 0,
  "change_file_count": 1,
  "change_line_count": 1,
  "diff_refs": null,
  "diffs": [
    {
      "a_mode": "100644",
      "added_lines": 0,
      "b_mode": "0",
      "binary": null,
      "blob_id": null,
      "collapsed": null,
      "deleted_file": false,
      "diff": null,
      "file_path": "test",
      "file_type": null,
      "line_count": null,
      "new_file": true,
      "new_path": "date2",
      "old_path": "date2",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": null
    }
  ],
  "removed_lines": 1,
  "too_large": false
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
