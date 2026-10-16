# CreateRepositoryLabel

创建仓库标签

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/labels`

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
  --name
    required    string    body    **参数解释：**
    标签名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --color
    optional    string    body    **参数解释：**
    标签颜色，以6位十六进制表示法给出，带有前导“#”符号（例如，#FFAABB）。
    **约束限制：**
    不涉及。
    **取值范围：**
    正则`^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --expires_at
    optional    string    body    **参数解释：**
    失效时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateRepositoryLabel/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateRepositoryLabel/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "color": "value",
    "description": "value",
    "expires_at": "value",
    "name": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateRepositoryLabel/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "color": "#6BC950",
  "description": "test1",
  "expires_at": "2030-05-16T00:00:00Z",
  "id": 76,
  "is_expired": false,
  "is_repository_label": true,
  "name": "test",
  "open_merge_requests_count": 0,
  "priority": 0,
  "text_color": "#FFFFFF"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
