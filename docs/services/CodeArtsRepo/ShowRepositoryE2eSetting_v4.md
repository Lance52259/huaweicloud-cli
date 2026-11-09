# ShowRepositoryE2eSetting

获取仓库下E2E设置信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/e2e-setting`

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  e2e_policies.auto_extract
    boolean    **参数解释：**
    是否开启单号自动提取。
    **取值范围：**
    true：开启单号自动提取，false：未开启单号自动提取。
  e2e_policies.prefix_symbol
    string    **参数解释：**
    自动提取时的单号前缀合集，英文逗号分隔。
    **取值范围：**
    单个前缀长度最多200个字符，最多允许配置10个前缀。
  e2e_policies.separator
    string    **参数解释：**
    自动提取时的分隔符。
  e2e_policies.suffix_symbol
    string    **参数解释：**
    自动提取时的单号后缀。
  req.active
    boolean    **参数解释：**
    是否开启集成CodeArts Req
    **取值范围：**
    true：开启集成CodeArts Req，false：未开启集成CodeArts Req。
  req.branches
    string    **参数解释：**
    应用排除状态和可关联类别限制的分支列表，该分支指代合并请求的目标分支，可支持多个分支用英文逗号拼接或者正则表达式，在项目层级和代码组层级只支持配置正则表达式。
  req.branches_type
    string    **参数解释：**
    分支的类型，文本或者正则表达式。
    **取值范围：**
    plain代表文本，regex代表正则表达式。
  req.project_type
    string    **参数解释：**
    关联的CodeArts Req项目类型。
    **取值范围：**
    scrum代表scrum类型项目，ipd代表IPD类型项目, xboard为看板类型项目。
  req.categories
    string    **参数解释：**
    可关联类型列表，逗号分隔。
  req.category_codes
    string    **参数解释：**
    可关联类型编码列表，逗号分隔。
  req.exclude_statuses
    string    **参数解释：**
    排除状态列表，逗号分隔。
  req.exclude_status_codes
    string    **参数解释：**
    排除状态编码列表，逗号分隔。
  link.active
    boolean    **参数解释：**
    是否开启集成Link服务
    **取值范围：**
    true：开启集成Link服务，false：未开启集成Link服务。
  link.url
    string    **参数解释：**
    Link服务的对接地址。
  link.app_auth_type
    string    **参数解释：**
    Link服务的对接鉴权类型，ak_sk代表使用ak和sk来鉴权。
  link.app_ak
    string    **参数解释：**
    Link服务的对接鉴权ak。
  link.app_sk
    string    **参数解释：**
    Link服务的对接鉴权sk，作为返回值时若已配置则返回掩码，掩码格式为************。
  link.categories
    string    **参数解释：**
    可关联类型列表，逗号分隔。
  link.exclude_statuses
    string    **参数解释：**
    排除状态列表，逗号分隔。
```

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
