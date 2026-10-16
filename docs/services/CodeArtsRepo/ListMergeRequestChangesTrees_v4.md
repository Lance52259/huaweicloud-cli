# ListMergeRequestChangesTrees

获取合并请求文件变更列表树

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes-trees`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --commit_id
    required    string    query    **参数解释：**
    commit ID。
    **取值范围：**
    字符串长度不少于1，不超过40。
  --approval_user_id
    optional    integer    query    **参数解释：**
    审核人ID。
  --from_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比源版本id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --to_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比目标版本id
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "approval_user_id": 1,
    "commit_id": "value",
    "from_diff_id": 1,
    "limit": 1,
    "offset": 1,
    "to_diff_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_show_my_approval_files": null,
  "tree": [
    {
      "diff": {
        "a_mode": "0",
        "b_mode": "100644",
        "deleted_file": false,
        "diff": "",
        "new_file": true,
        "new_path": "test2",
        "old_path": "test2",
        "renamed_file": false,
        "too_large": false
      },
      "file_path": "test2",
      "file_type": "file",
      "level": 1,
      "title": "test2"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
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
