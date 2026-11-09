# UpdateRepositoryLabel

修改仓库标签

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/label`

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
  --new_name
    optional    string    body    **参数解释：**
    新标签名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --priority
    optional    integer    body    **参数解释：**
    优先级。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-30
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "color": "string",
    "description": "string",
    "expires_at": "string",
    "name": "string",
    "new_name": "string",
    "priority": 0
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    标签ID。
    **取值范围：**
    1-2147483647
  name
    string    **参数解释：**
    标签名。
    **取值范围：**
    不涉及。
  color
    string    **参数解释：**
    标签颜色，以6位十六进制表示法给出，带有前导“#”符号（例如，#FFAABB）。
    **取值范围：**
    正则`^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
  description
    string    **参数解释：**
    描述。
    **取值范围：**
    不涉及。
  text_color
    string    **参数解释：**
    字体颜色，以6位十六进制表示法给出，带有前导“#”符号（例如，#FFAABB）。
    **取值范围：**
    正则`^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
  expires_at
    string    **参数解释：**
    失效时间。
    **取值范围：**
    不涉及。
  is_expired
    boolean    **参数解释：**
    是否失效。
    **取值范围：**
    不涉及。
  open_merge_requests_count
    integer    **参数解释：**
    关联开启状态MR的数量。
    **约束限制：**
    MR仓库返回此字段。
    **取值范围：**
    0-2147483647
  open_change_request_count
    integer    **参数解释：**
     关联开启状态CR的数量。
     **约束限制：**
     CR仓库返回此字段。
     **取值范围：**
     0-2147483647
  priority
    integer    **参数解释：**
    优先级
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "color": "#000",
  "description": "4562",
  "expires_at": null,
  "id": 24,
  "is_expired": false,
  "name": "bug22231",
  "open_merge_requests_count": 0,
  "priority": 0,
  "text_color": "#FFFFFF"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
