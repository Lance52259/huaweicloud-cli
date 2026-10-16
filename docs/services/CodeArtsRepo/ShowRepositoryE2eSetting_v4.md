# ShowRepositoryE2eSetting

获取仓库下E2E设置信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/e2e-setting`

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
  --take_effect
    optional    boolean    query    **参数解释：**
    是否查询生效的E2E配置。
    **取值范围：**
    true：查询仓库实际生效的E2E配置，比如继承自代码组或者项目的E2E设置，false：查询仓库自身的E2E配置。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryE2eSetting/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "e2e_policies": {
    "auto_extract": true,
    "prefix_symbol": "TicketNo",
    "separator": ";",
    "suffix_symbol": "\\\\n"
  },
  "link": {
    "active": true,
    "app_ak": "testak",
    "app_auth_type": "ak_sk",
    "app_sk": "************",
    "categories": "IR",
    "exclude_statuses": "新建",
    "url": "https://demo.com"
  },
  "req": {
    "active": true,
    "branches": "dev",
    "branches_type": "plain",
    "categories": "Epic,Story",
    "category_codes": "5,7",
    "exclude_status_codes": "1,3",
    "exclude_statuses": "新建,已解决",
    "project_type": "scrum"
  }
}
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
