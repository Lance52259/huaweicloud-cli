# UpdateRepositoryRemoteMirror

更新仓库镜像信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/remote-mirror`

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
  --endpoint_uuid
    optional    string    body    **参数解释：**
     拓展点UUID。
    **取值范围：**
    不涉及。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --mirroring_enabled
    optional    boolean    body    **参数解释：**
     开启定时同步
    **取值范围：**
    - true，不开启定时同步。
    - false，开启定时同步。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --sync_branch_type
    optional    string    body    **参数解释：**
     分支同步。
    **取值范围：**
    - all，同步全部分支。
    - default，同步默认分支。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --url
    optional    string    body    **参数解释：**
    源仓地址。
    **取值范围：**
    不涉及。
    **约束限制：**
    以 http:// 或 https:// 开头。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "endpoint_uuid": "value",
    "mirroring_enabled": true,
    "sync_branch_type": "value",
    "url": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_uuid": "dd19c11ea8464520bc8de7cbdf4418a8",
  "mirroring_enabled": true,
  "sync_branch_type": "all",
  "url": "https://gitee.com/mars167/git-flow-test.git"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
