# CreateRepositorySystemLabels

创建仓库系统标签

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/system-labels`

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
hcloud CodeArtsRepo CreateRepositorySystemLabels/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "color": "#CC0033",
    "description": "Fix bug",
    "expires_at": null,
    "id": 196,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Bug",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#f90027",
    "description": "Fix critical defects",
    "expires_at": null,
    "id": 197,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Critical",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#428BCA",
    "description": "New features",
    "expires_at": null,
    "id": 198,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Feature",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#F0AD4E",
    "description": "Fix major defects",
    "expires_at": null,
    "id": 199,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Major",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#0033CC",
    "description": "Fix minor defects",
    "expires_at": null,
    "id": 200,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Minor",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  },
  {
    "color": "#A8D695",
    "description": "Optimization suggestions",
    "expires_at": null,
    "id": 201,
    "is_expired": false,
    "is_repository_label": true,
    "name": "Suggestion",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#333333"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
